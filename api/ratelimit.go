package api

import (
	"log/slog"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alextanhongpin/core/http/response"
)

// Limit allows Burst requests at once from one client, and then one more per
// Every.
type Limit struct {
	Burst int
	Every time.Duration
}

// The limits of the routes that need no token. An office or an event can share
// one address, so they leave room for several people at once.
var (
	signupLimit     = Limit{Burst: 5, Every: 2 * time.Minute}
	loginLimit      = Limit{Burst: 10, Every: 30 * time.Second}
	viewFormLimit   = Limit{Burst: 60, Every: time.Second}
	submitFormLimit = Limit{Burst: 10, Every: 30 * time.Second}
)

// maxRateLimitClients bounds the memory of one limit, at about 100 bytes each.
const maxRateLimitClients = 100_000

// RateLimiter limits requests per client address. The counts are in memory, so
// each instance of the server counts for itself and a restart forgets them.
type RateLimiter struct {
	proxyHops int
	now       func() time.Time
	warnProxy sync.Once
}

// NewRateLimiter returns a limiter for a server behind proxyHops reverse
// proxies. With 0 the client is whoever opened the connection, and
// X-Forwarded-For is ignored because anyone can send it.
func NewRateLimiter(proxyHops int) *RateLimiter {
	return &RateLimiter{proxyHops: proxyHops, now: time.Now}
}

// Limit returns a middleware with its own count per client. A request over the
// limit gets 429 with Retry-After and does not reach the handler.
func (l *RateLimiter) Limit(limit Limit) Middleware {
	b := &buckets{limit: limit, max: maxRateLimitClients, full: map[netip.Prefix]time.Time{}}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if wait := b.take(l.client(r), l.now()); wait > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
				response.ErrorJSON(w, ErrTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// client is the network that r comes from: one IPv4 address, or an IPv6 /64,
// which is what a single customer usually gets.
func (l *RateLimiter) client(r *http.Request) netip.Prefix {
	addr := parseAddr(r.RemoteAddr)
	forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
	switch {
	case forwarded == "":
	case l.proxyHops == 0:
		l.warnProxy.Do(func() {
			slog.WarnContext(r.Context(), "X-Forwarded-For is ignored; if the server is behind a proxy, set TRUSTED_PROXY_HOPS, or all visitors share one rate limit")
		})
	default:
		// Each proxy appends the address it saw, so only the last proxyHops
		// entries are not the client's own claim.
		hops := strings.Split(forwarded, ",")
		if i := len(hops) - l.proxyHops; i >= 0 {
			if a := parseAddr(strings.TrimSpace(hops[i])); a.IsValid() {
				addr = a
			}
		}
	}
	bits := 32
	if addr.Is6() {
		bits = 64
	}
	// The zero Prefix, for an address that does not parse, is a client too.
	p, _ := addr.Prefix(bits)
	return p
}

func parseAddr(s string) netip.Addr {
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap().WithZone("")
	}
	a, _ := netip.ParseAddr(strings.Trim(s, "[]"))
	return a.Unmap().WithZone("")
}

// buckets is a token bucket per client, kept as the time at which the bucket is
// full again. A client whose time has passed needs no entry.
type buckets struct {
	limit Limit
	max   int

	mu    sync.Mutex
	full  map[netip.Prefix]time.Time
	swept time.Time
}

// take uses one token, or returns how long until there is one.
func (b *buckets) take(client netip.Prefix, now time.Time) time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()

	full, known := b.full[client]
	if full.Before(now) {
		full = now
	}
	if wait := full.Sub(now) - time.Duration(b.limit.Burst-1)*b.limit.Every; wait > 0 {
		return wait
	}
	if !known {
		b.makeRoom(now)
	}
	b.full[client] = full.Add(b.limit.Every)
	return 0
}

// makeRoom drops the clients with a full bucket, at most once a minute because
// it visits all of them. If there are still too many, any one has to go.
func (b *buckets) makeRoom(now time.Time) {
	if now.Sub(b.swept) >= time.Minute {
		b.swept = now
		for c, full := range b.full {
			if !full.After(now) {
				delete(b.full, c)
			}
		}
	}
	if len(b.full) < b.max {
		return
	}
	for c := range b.full {
		delete(b.full, c)
		return
	}
}
