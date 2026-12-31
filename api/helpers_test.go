package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/go-lead/adapter"
	"github.com/alextanhongpin/go-lead/api"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/snapshot"
)

// Request/response pairs are snapshotted to testdata/<TestName>/<subtest>.snap.
// Create or regenerate them with: go test ./api/... -snapshot.update

var secret = []byte("0123456789abcdef0123456789abcdef")

var john = domain.User{
	ID:        1,
	Username:  "john",
	Email:     "john@mail.com",
	CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	UpdatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
}

// do sends a request to mux, recording it in t's snapshot.
func do(t *testing.T, mux *http.ServeMux, method, target, body string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	// JWTs embed their expiry, so redact tokens in headers and JSON bodies to
	// keep snapshots stable.
	snap := snapshot.New(t,
		snapshot.Filter(`Bearer [\w-]+\.[\w-]+\.[\w-]+`, "Bearer [REDACTED]"),
		snapshot.Filter(`"access_token":\s*"[^"]*"`, `"access_token": "[REDACTED]"`),
	)
	h := snap.HTTP(mux)

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// bearer returns an Authorization header for a token issued for userID.
func bearer(t *testing.T, userID int64) map[string]string {
	t.Helper()
	issuer, err := adapter.NewJWTIssuer(secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	token, err := issuer.Issue(userID)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"Authorization": "Bearer " + token.AccessToken}
}

func requireAuth() api.Middleware { return api.RequireAuth(secret, adapter.TokenIssuerName) }

// newRequest and record are do without a snapshot, for bodies too large to keep.
func newRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func record(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
