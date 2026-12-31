package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

// RequestIDHeader carries the request id on requests and responses.
const RequestIDHeader = "X-Request-Id"

const maxRequestIDLen = 128

type requestLogKey struct{}

// requestState is shared between the middleware and handlers deeper in the chain.
type requestState struct {
	id     string
	userID atomic.Int64
}

// RequestLogMiddleware propagates (when valid) or generates X-Request-Id, sets it on the
// response, stores it in the context, and after the handler returns logs one
// line: method, route pattern, status, duration_ms, request_id and, when an
// auth middleware called SetUserID, user_id. It never logs headers, query
// strings, bodies or tokens. Log level is info (error for 5xx).
func RequestLogMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			st := &requestState{id: r.Header.Get(RequestIDHeader)}
			if !validRequestID(st.id) {
				st.id = newRequestID()
			}
			w.Header().Set(RequestIDHeader, st.id)
			sw := &statusWriter{ResponseWriter: w}

			// Keep the derived request: ServeMux sets Pattern on the request
			// it routes, which is this copy, not r.
			r = r.WithContext(context.WithValue(r.Context(), requestLogKey{}, st))
			next.ServeHTTP(sw, r)

			status := sw.status
			if status == 0 {
				status = http.StatusOK
			}
			route := r.Pattern
			if route == "" {
				route = "unmatched"
			}
			attrs := []slog.Attr{
				slog.String("method", r.Method),
				slog.String("route", route),
				slog.Int("status", status),
				slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
				slog.String("request_id", st.id),
			}
			if uid := st.userID.Load(); uid > 0 {
				attrs = append(attrs, slog.Int64("user_id", uid))
			}
			level := slog.LevelInfo
			if status >= 500 {
				level = slog.LevelError
			}
			logger.LogAttrs(r.Context(), level, "request", attrs...)
		})
	}
}

// RequestID returns the request id stored by RequestLogMiddleware, or "" outside it.
func RequestID(ctx context.Context) string {
	if st, ok := ctx.Value(requestLogKey{}).(*requestState); ok {
		return st.id
	}
	return ""
}

// SetUserID records the authenticated user for the request log line. It is a
// no-op outside RequestLogMiddleware.
func SetUserID(ctx context.Context, id int64) {
	if st, ok := ctx.Value(requestLogKey{}).(*requestState); ok {
		st.userID.Store(id)
	}
}

func validRequestID(s string) bool {
	if s == "" || len(s) > maxRequestIDLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '.', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}

func newRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
