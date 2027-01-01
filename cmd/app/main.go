package main

import (
	"cmp"
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // Stats use the caller's timezone, and the image may have no zoneinfo.

	"github.com/alextanhongpin/core/http/server"
	"github.com/alextanhongpin/go-lead/adapter"
	"github.com/alextanhongpin/go-lead/api"
	"github.com/alextanhongpin/go-lead/db"
	"github.com/alextanhongpin/go-lead/db/storage"
	"github.com/alextanhongpin/go-lead/usecase"
	"github.com/alextanhongpin/go-lead/web"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

const defaultMaxOpenConns = 25

func main() {
	healthcheck := flag.Bool("healthcheck", false, "probe GET /healthz on the local server and exit 0 if healthy (for container healthchecks)")
	flag.Parse()

	logLevel, err := parseLogLevel(os.Getenv("LOG_LEVEL"))
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)
	if err != nil {
		fatal(logger, "invalid LOG_LEVEL", "error", err)
	}
	port := cmp.Or(os.Getenv("PORT"), "8080")

	if *healthcheck {
		os.Exit(probe(port))
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fatal(logger, "DATABASE_URL is required")
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		fatal(logger, "JWT_SECRET is required")
	}
	jwtTTL, err := envDuration("JWT_TTL", adapter.DefaultTokenTTL)
	if err != nil {
		fatal(logger, "invalid JWT_TTL", "error", err)
	}
	// Checks JWT_SECRET is at least 32 bytes and JWT_TTL is in (0, 24h].
	issuer, err := adapter.NewJWTIssuer([]byte(jwtSecret), jwtTTL)
	if err != nil {
		fatal(logger, "invalid JWT configuration", "error", err)
	}
	maxOpenConns, err := envInt("DB_MAX_OPEN_CONNS", defaultMaxOpenConns)
	if err != nil {
		fatal(logger, "invalid DB_MAX_OPEN_CONNS", "error", err)
	}

	proxyHops, err := envProxyHops("TRUSTED_PROXY_HOPS")
	if err != nil {
		fatal(logger, "invalid TRUSTED_PROXY_HOPS", "error", err)
	}

	if err := db.Migrate(dsn); err != nil {
		fatal(logger, "failed to migrate", "error", err)
	}

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		fatal(logger, "failed to open database", "error", err)
	}
	defer func() { _ = conn.Close() }()

	conn.SetMaxOpenConns(maxOpenConns)
	conn.SetMaxIdleConns(maxOpenConns)
	conn.SetConnMaxLifetime(30 * time.Minute)
	conn.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = conn.PingContext(ctx)
	cancel()
	if err != nil {
		fatal(logger, "failed to ping database", "error", err)
	}

	hasher, err := adapter.NewPasswordHasher(bcrypt.DefaultCost, adapter.DefaultHashConcurrency)
	if err != nil {
		fatal(logger, "failed to create password hasher", "error", err)
	}

	handler, err := newHandler(conn, []byte(jwtSecret), issuer, hasher, api.NewRateLimiter(proxyHops), logger)
	if err != nil {
		fatal(logger, "failed to load docs", "error", err)
	}

	logger.Info("listening", "port", port, "db_max_open_conns", maxOpenConns, "jwt_ttl", jwtTTL)
	if err := server.ListenAndServe(":"+port, handler); err != nil {
		fatal(logger, "server failed", "error", err)
	}
}

// newHandler wires storage, usecases and API handlers on conn and returns the
// server's root handler. It is separate from main so that the end-to-end test
// runs the same wiring.
func newHandler(conn *sql.DB, jwtSecret []byte, issuer *adapter.JWTIssuer, hasher *adapter.PasswordHasher, limiter *api.RateLimiter, logger *slog.Logger) (http.Handler, error) {
	repo := storage.NewPostgres(conn)
	users := usecase.NewUserUsecase(repo, hasher)
	authUC := usecase.NewAuthUsecase(users, repo, hasher, issuer)
	leadRepo := storage.NewLeadRepository(repo.DB)
	leads := usecase.NewLeadUsecase(leadRepo)
	forms := usecase.NewFormUsecase(storage.NewFormRepository(repo.DB), leadRepo, adapter.SlugGenerator{})
	requireAuth := api.RequireAuth(jwtSecret, adapter.TokenIssuerName)

	logRequests := api.RequestLogMiddleware(logger)

	routes := http.NewServeMux()
	api.NewAuthHandler(authUC, logger).Register(routes, limiter)
	api.NewMeHandler(users, logger).Register(routes, requireAuth)
	api.NewLeadHandler(leads, logger).Register(routes, requireAuth)
	api.NewFormHandler(forms, logger).Register(routes, requireAuth, limiter)

	site := http.NewServeMux()
	site.Handle("GET /healthz", api.HealthHandler(conn, 2*time.Second))
	// Serve the generated Redoc page and bundled spec from the binary.
	docs, err := fs.Sub(api.Docs, "gen")
	if err != nil {
		return nil, err
	}
	site.Handle("GET /docs/", http.StripPrefix("/docs/", http.FileServerFS(docs)))
	frontend, err := web.Handler()
	if err != nil {
		return nil, err
	}
	site.Handle("GET /", frontend)

	// The API has a prefix so that its paths cannot collide with the frontend's.
	// Each side has its own logging middleware, inside StripPrefix, because it
	// reads the route pattern from the request that the inner mux matched.
	root := http.NewServeMux()
	root.Handle("/api/", http.StripPrefix("/api", logRequests(routes)))
	root.Handle("/", logRequests(site))
	return root, nil
}

// fatal logs at error level and exits, keeping startup failures in the same
// structured format as the rest of the logs.
func fatal(logger *slog.Logger, msg string, args ...any) {
	logger.Error(msg, args...)
	os.Exit(1)
}

// parseLogLevel maps LOG_LEVEL (debug, info, warn, error; case-insensitive) to
// a slog level. Empty means info. On error it still returns info.
func parseLogLevel(v string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return slog.LevelInfo, fmt.Errorf("must be one of debug, info, warn, error, got %q", v)
}

func envInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, strconv.ErrRange
	}
	return n, nil
}

// envProxyHops reads how many reverse proxies are in front of the server; unset
// is none.
func envProxyHops(key string) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, err
	}
	if n < 0 || n > 10 {
		return 0, strconv.ErrRange
	}
	return n, nil
}

// envDuration parses a time.ParseDuration env var, returning fallback when it
// is unset. Range checks belong to the caller.
func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return time.ParseDuration(v)
}

// probe is used by `app -healthcheck`, so the distroless image (which has no
// curl/wget) can still run a container healthcheck.
func probe(port string) int {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
