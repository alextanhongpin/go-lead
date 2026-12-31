package api_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/alextanhongpin/go-lead/adapter"
	"github.com/alextanhongpin/go-lead/api"
	"github.com/go-openapi/testify/assert"
	"github.com/golang-jwt/jwt/v5"
)

// sign builds a token with exactly the given claims, bypassing the issuer so
// tests can produce tokens the issuer never would.
func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.RegisteredClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func validClaims() jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject:   "42",
		Issuer:    adapter.TokenIssuerName,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
}

func TestAuthMiddleware(t *testing.T) {
	edit := func(f func(*jwt.RegisteredClaims)) jwt.RegisteredClaims {
		c := validClaims()
		f(&c)
		return c
	}

	tests := map[string]struct {
		token string // empty means no Authorization header
		want  int
		id    int64
	}{
		"valid": {sign(t, jwt.SigningMethodHS256, secret, validClaims()), http.StatusOK, 42},
		"wrong secret": {sign(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-123"), validClaims()),
			http.StatusUnauthorized, 0},
		"non-numeric sub": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) { c.Subject = "tester" })),
			http.StatusUnauthorized, 0},
		"zero sub": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) { c.Subject = "0" })),
			http.StatusUnauthorized, 0},
		"negative sub": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) { c.Subject = "-1" })),
			http.StatusUnauthorized, 0},
		"missing sub": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) { c.Subject = "" })),
			http.StatusUnauthorized, 0},
		"missing exp": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil })),
			http.StatusUnauthorized, 0},
		"expired": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) {
			c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
		})), http.StatusUnauthorized, 0},
		"not yet valid": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) {
			c.NotBefore = jwt.NewNumericDate(time.Now().Add(time.Hour))
		})), http.StatusUnauthorized, 0},
		"wrong issuer": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) { c.Issuer = "someone-else" })),
			http.StatusUnauthorized, 0},
		"missing issuer": {sign(t, jwt.SigningMethodHS256, secret, edit(func(c *jwt.RegisteredClaims) { c.Issuer = "" })),
			http.StatusUnauthorized, 0},
		"other HMAC algorithm": {sign(t, jwt.SigningMethodHS512, secret, validClaims()), http.StatusUnauthorized, 0},
		"alg none":             {sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims()), http.StatusUnauthorized, 0},
		"garbage":              {"not-a-jwt", http.StatusUnauthorized, 0},
		"no token":             {"", http.StatusUnauthorized, 0},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var gotID int64
			var reached bool
			h := requireAuth()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
				gotID, _ = api.UserID(r.Context())
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			is := assert.New(t)
			is.Equal(tc.want, rec.Code)
			is.Equal(tc.want == http.StatusOK, reached)
			is.Equal(tc.id, gotID)
			if tc.want == http.StatusUnauthorized {
				is.Contains(rec.Header().Get("WWW-Authenticate"), "Bearer")
			}
		})
	}
}

func TestOptionalAuth(t *testing.T) {
	run := func(header string) (code int, id int64, ok bool) {
		h := api.OptionalAuth(secret, adapter.TokenIssuerName)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok = api.UserID(r.Context())
			w.WriteHeader(http.StatusOK)
		}))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, id, ok
	}

	t.Run("anonymous passes without a user", func(t *testing.T) {
		code, _, ok := run("")
		is := assert.New(t)
		is.Equal(http.StatusOK, code)
		is.False(ok)
	})

	t.Run("valid token sets the user", func(t *testing.T) {
		code, id, ok := run("Bearer " + sign(t, jwt.SigningMethodHS256, secret, validClaims()))
		is := assert.New(t)
		is.Equal(http.StatusOK, code)
		is.True(ok)
		is.Equal(int64(42), id)
	})

	t.Run("invalid token is still rejected", func(t *testing.T) {
		expired := validClaims()
		expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
		code, _, ok := run("Bearer " + sign(t, jwt.SigningMethodHS256, secret, expired))
		is := assert.New(t)
		is.Equal(http.StatusUnauthorized, code)
		is.False(ok)
	})

	t.Run("bad sub is rejected", func(t *testing.T) {
		c := validClaims()
		c.Subject = strconv.Itoa(0)
		code, _, _ := run("Bearer " + sign(t, jwt.SigningMethodHS256, secret, c))
		assert.Equal(t, http.StatusUnauthorized, code)
	})
}
