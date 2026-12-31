package web

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	h := handler(fstest.MapFS{
		"index.html":         {Data: []byte("the app")},
		"assets/app-1234.js": {Data: []byte("js")},
	})
	tests := map[string]struct {
		status      int
		body, cache string
		framed      bool
	}{
		"/":                   {200, "the app", "no-cache", false},
		"/leads":              {200, "the app", "no-cache", false},
		"/f/slug":             {200, "the app", "no-cache", true},
		"/assets/app-1234.js": {200, "js", "public, max-age=31536000, immutable", false},
		"/assets/gone.js":     {404, "404", "", false},
	}
	for path, tc := range tests {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.body) {
				t.Errorf("got %d %q, want %d %q", rec.Code, rec.Body, tc.status, tc.body)
			}
			if got := rec.Header().Get("Cache-Control"); got != tc.cache {
				t.Errorf("Cache-Control: got %q, want %q", got, tc.cache)
			}
			if got := strings.HasSuffix(rec.Header().Get("Content-Security-Policy"), "frame-ancestors *"); got != tc.framed {
				t.Errorf("can be framed: got %v, want %v", got, tc.framed)
			}
		})
	}
}

func TestHandlerWithoutBuild(t *testing.T) {
	rec := httptest.NewRecorder()
	handler(fstest.MapFS{}).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "make web") {
		t.Errorf("got %d %q", rec.Code, rec.Body)
	}
}
