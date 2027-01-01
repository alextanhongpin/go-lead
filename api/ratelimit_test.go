package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestRateLimit(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := NewRateLimiter(0)
	limiter.now = func() time.Time { return now }
	reached := 0
	h := limiter.Limit(Limit{Burst: 2, Every: 10 * time.Second})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached++ }))
	send := func(addr string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequestWithContext(t.Context(), "POST", "/", nil)
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: got status %d, want %d", addr, w.Code, want)
		}
		return w
	}

	send("1.1.1.1:1", 200)
	now = now.Add(time.Second)
	send("1.1.1.1:2", 200)
	w := send("1.1.1.1:3", 429)
	if got := w.Header().Get("Retry-After"); got != "9" {
		t.Errorf("Retry-After: got %q, want 9", got)
	}
	if !strings.Contains(w.Body.String(), "request/too_many") {
		t.Errorf("body: got %s", w.Body)
	}
	if reached != 2 {
		t.Errorf("the handler ran %d times, want 2", reached)
	}
	send("2.2.2.2:1", 200)

	// A refused request does not push the wait further away.
	now = now.Add(9 * time.Second)
	send("1.1.1.1:4", 200)
	send("1.1.1.1:5", 429)

	// A long pause refills the burst and no more.
	now = now.Add(time.Hour)
	send("1.1.1.1:6", 200)
	send("1.1.1.1:7", 200)
	send("1.1.1.1:8", 429)
}

func TestRateLimitClient(t *testing.T) {
	for name, tt := range map[string]struct {
		hops      int
		remote    string
		forwarded []string
		want      string
	}{
		"direct":                       {0, "1.1.1.1:5", nil, "1.1.1.1/32"},
		"header without a proxy":       {0, "1.1.1.1:5", []string{"9.9.9.9"}, "1.1.1.1/32"},
		"one proxy":                    {1, "10.0.0.1:5", []string{"2.2.2.2"}, "2.2.2.2/32"},
		"forged entry before it":       {1, "10.0.0.1:5", []string{"9.9.9.9, 2.2.2.2"}, "2.2.2.2/32"},
		"forged header before it":      {1, "10.0.0.1:5", []string{"9.9.9.9", "2.2.2.2"}, "2.2.2.2/32"},
		"two proxies":                  {2, "10.0.0.1:5", []string{"9.9.9.9, 2.2.2.2, 10.0.0.2"}, "2.2.2.2/32"},
		"fewer entries than proxies":   {2, "10.0.0.1:5", []string{"2.2.2.2"}, "10.0.0.1/32"},
		"garbage":                      {1, "10.0.0.1:5", []string{"unknown"}, "10.0.0.1/32"},
		"with a port":                  {1, "10.0.0.1:5", []string{"2.2.2.2:80"}, "2.2.2.2/32"},
		"IPv6 is a /64":                {0, "[2001:db8:1:2:3::4]:5", nil, "2001:db8:1:2::/64"},
		"IPv4 in IPv6":                 {0, "[::ffff:1.1.1.1]:5", nil, "1.1.1.1/32"},
		"IPv6 in the header":           {1, "10.0.0.1:5", []string{"2001:db8::1"}, "2001:db8::/64"},
		"no address is one client too": {0, "", nil, netip.Prefix{}.String()},
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), "GET", "/", nil)
			r.RemoteAddr = tt.remote
			r.Header["X-Forwarded-For"] = tt.forwarded
			if got := NewRateLimiter(tt.hops).client(r).String(); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestRateLimitMemoryIsBounded(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	b := &buckets{limit: Limit{Burst: 1, Every: time.Hour}, max: 3, full: map[netip.Prefix]time.Time{}}
	take := func(i int) { b.take(netip.MustParsePrefix(fmt.Sprintf("10.0.0.%d/32", i)), now) }
	for i := range 10 {
		take(i)
	}
	if len(b.full) != 3 {
		t.Errorf("got %d clients, want 3", len(b.full))
	}
	now = now.Add(2 * time.Hour)
	take(20)
	if len(b.full) != 1 {
		t.Errorf("got %d clients after they expired, want 1", len(b.full))
	}
}
