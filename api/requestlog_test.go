package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/alextanhongpin/go-lead/api"
)

type memHandler struct {
	mu   sync.Mutex
	recs []slog.Record
}

func (h *memHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *memHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.recs = append(h.recs, r)
	return nil
}
func (h *memHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *memHandler) WithGroup(string) slog.Handler      { return h }

func attrs(r slog.Record) map[string]any {
	m := map[string]any{}
	r.Attrs(func(a slog.Attr) bool { m[a.Key] = a.Value.Any(); return true })
	return m
}

func serve(t *testing.T, reqID string) (*httptest.ResponseRecorder, *memHandler) {
	t.Helper()
	h := &memHandler{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /things/{id}", func(w http.ResponseWriter, r *http.Request) {
		api.SetUserID(r.Context(), 7)
		if api.RequestID(r.Context()) == "" {
			t.Error("request id missing from context")
		}
		w.WriteHeader(http.StatusTeapot)
	})
	srv := api.RequestLogMiddleware(slog.New(h))(mux)

	r := httptest.NewRequest(http.MethodGet, "/things/9?token=secret", nil)
	r.Header.Set("Authorization", "Bearer super-secret")
	if reqID != "" {
		r.Header.Set(api.RequestIDHeader, reqID)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, r)
	return w, h
}

func TestRequestLogMiddlewareLogsRequest(t *testing.T) {
	w, h := serve(t, "abc-123_.X")
	if len(h.recs) != 1 {
		t.Fatalf("got %d log records, want 1", len(h.recs))
	}
	a := attrs(h.recs[0])
	want := map[string]any{
		"method": "GET", "route": "GET /things/{id}", "status": int64(418),
		"request_id": "abc-123_.X", "user_id": int64(7),
	}
	for k, v := range want {
		if a[k] != v {
			t.Errorf("%s = %v, want %v", k, a[k], v)
		}
	}
	if _, ok := a["duration_ms"]; !ok {
		t.Error("duration_ms missing")
	}
	if got := w.Header().Get(api.RequestIDHeader); got != "abc-123_.X" {
		t.Errorf("response id = %q", got)
	}
	for k, v := range a {
		if s, ok := v.(string); ok && (strings.Contains(s, "secret") || strings.Contains(s, "Bearer")) {
			t.Errorf("attr %s leaks sensitive data: %q", k, s)
		}
	}
}

func TestRequestLogMiddlewareReplacesInvalidID(t *testing.T) {
	for _, bad := range []string{"has space", "semi;colon", "new\nline", strings.Repeat("a", 129), ""} {
		w, h := serve(t, bad)
		got := w.Header().Get(api.RequestIDHeader)
		if got == bad || len(got) != 32 {
			t.Errorf("id %q: got %q, want generated 32-char id", bad, got)
		}
		if attrs(h.recs[0])["request_id"] != got {
			t.Errorf("logged id differs from response id")
		}
	}
	if w, _ := serve(t, strings.Repeat("a", 128)); w.Header().Get(api.RequestIDHeader) != strings.Repeat("a", 128) {
		t.Error("128-char id should be kept")
	}
}

func TestRequestLogMiddlewareUnmatchedAndAnonymous(t *testing.T) {
	h := &memHandler{}
	srv := api.RequestLogMiddleware(slog.New(h))(http.NewServeMux())
	srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/nope", nil))
	a := attrs(h.recs[0])
	if a["route"] != "unmatched" || a["status"] != int64(404) {
		t.Errorf("attrs = %v", a)
	}
	if _, ok := a["user_id"]; ok {
		t.Error("user_id must be absent for anonymous requests")
	}
}
