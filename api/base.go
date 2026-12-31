package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/alextanhongpin/core/http/handler"
	"github.com/alextanhongpin/core/http/request"
	"github.com/alextanhongpin/go-lead/domain"
)

// ownerHandler is embedded by handlers whose routes belong to the caller.
type ownerHandler struct {
	handler.BaseHandler
}

func newOwnerHandler(logger *slog.Logger) ownerHandler {
	return ownerHandler{BaseHandler: handler.BaseHandler{}.WithLogger(logger)}
}

// owned adapts fn, which gets the caller's id, to a handler. An error that fn
// returns becomes the response, so fn must not write one before it fails.
//
// domain.ErrUserNotFound means that the token's user was deleted since it was
// issued. It is reported as 401 auth/invalid_token, as on /me.
func (h ownerHandler) owned(fn func(w http.ResponseWriter, r *http.Request, ownerID int64) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ownerID, ok := UserID(r.Context())
		if !ok {
			h.invalidToken(w, r)
			return
		}
		if err := fn(w, r, ownerID); err != nil {
			if errors.Is(err, domain.ErrUserNotFound) {
				h.invalidToken(w, r)
				return
			}
			h.Next(w, r, err)
		}
	})
}

func (h ownerHandler) invalidToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
	h.Next(w, r, domain.ErrInvalidToken)
}

// decode reads a required JSON body into v.
func decode(r *http.Request, v any, opts ...request.DecodeOption) error {
	if err := request.DecodeJSON(r, v, append(opts, request.WithRequired())...); err != nil {
		return errors.Join(ErrInvalidJSON, err)
	}
	return nil
}

// deref returns the zero value for a field that was left out.
func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
