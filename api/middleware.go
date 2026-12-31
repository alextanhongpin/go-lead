package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/alextanhongpin/core/http/auth"
)

// Middleware wraps a handler, as RequireAuth and OptionalAuth return.
type Middleware = func(http.Handler) http.Handler

var (
	errBadIssuer  = errors.New("invalid token issuer")
	errBadSubject = errors.New("invalid token subject")
)

// rejectReason names why a bearer token was rejected, for the warn log. It
// maps to fixed strings so nothing from the token or the parser's error text
// reaches the logs.
func rejectReason(r *http.Request, err error) string {
	switch {
	case errors.Is(err, errBadIssuer):
		return "bad_issuer_or_missing_exp"
	case errors.Is(err, errBadSubject):
		return "bad_subject"
	case errors.Is(err, auth.ErrTokenExpired):
		return "expired"
	case errors.Is(err, auth.ErrTokenInvalid):
		return "malformed_or_bad_signature"
	}
	if _, ok := auth.BearerAuth(r); !ok {
		return "missing"
	}
	return "invalid"
}

// rejectBearer logs why the token was rejected (never the token itself or the
// Authorization header) and sends the standard 401. It logs through
// slog.Default at request time, which cmd/app configures at startup.
func rejectBearer(w http.ResponseWriter, r *http.Request, err error) {
	slog.WarnContext(r.Context(), "bearer token rejected",
		"reason", rejectReason(r, err),
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", RequestID(r.Context()),
	)
	auth.DefaultBearerErrorHandler(w, r, err)
}

// RequireAuth rejects requests without a valid bearer JWT with 401 and a
// WWW-Authenticate header. A valid token is HS256, signed with secret, not
// expired (exp is required), issued by issuer, and has a sub that is a
// positive int64 user id, which the wrapped handler reads with api.UserID.
// It does not check that the user still exists.
func RequireAuth(secret []byte, issuer string) Middleware {
	return bearer(secret, issuer, false)
}

// OptionalAuth lets requests without an Authorization bearer token through
// anonymously (api.UserID reports false). A token that is present but
// invalid, expired or stale is still rejected with 401, even on a public
// route.
func OptionalAuth(secret []byte, issuer string) Middleware {
	return bearer(secret, issuer, true)
}

func bearer(secret []byte, issuer string, optional bool) Middleware {
	return func(next http.Handler) http.Handler {
		// verified runs after auth.BearerHandlerWithConfig has checked the
		// signature, algorithm, exp and nbf, and stored the claims.
		verified := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.ClaimsContext.Value(r.Context())
			if !ok {
				// Optional auth without a token.
				next.ServeHTTP(w, r)
				return
			}
			if claims.ExpiresAt == nil || claims.Issuer != issuer {
				rejectBearer(w, r, errBadIssuer)
				return
			}
			id, err := strconv.ParseInt(claims.Subject, 10, 64)
			if err != nil || id <= 0 {
				rejectBearer(w, r, errBadSubject)
				return
			}
			SetUserID(r.Context(), id)
			next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), id)))
		})

		return auth.BearerHandlerWithConfig(verified, auth.BearerAuthConfig{
			Secret:   secret,
			Optional: optional,
			OnError:  rejectBearer,
		})
	}
}
