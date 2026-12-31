package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/alextanhongpin/core/http/handler"
	"github.com/alextanhongpin/core/http/response"
	"github.com/alextanhongpin/go-lead/api/gen/apiclientmodel"
	"github.com/alextanhongpin/go-lead/domain"
)

// UserUsecase is what the /me handlers need; *usecase.UserUsecase and
// *usecasemock.UserUsecase both satisfy it.
type UserUsecase interface {
	FindUser(ctx context.Context, id int64) (*domain.User, error)
	DeleteUser(ctx context.Context, id int64) error
}

type MeHandler struct {
	handler.BaseHandler
	users UserUsecase
}

func NewMeHandler(users UserUsecase, logger *slog.Logger) *MeHandler {
	return &MeHandler{
		BaseHandler: handler.BaseHandler{}.WithLogger(logger),
		users:       users,
	}
}

// Register mounts the routes from api/docs/paths/me.yaml behind requireAuth.
func (h *MeHandler) Register(mux *http.ServeMux, requireAuth Middleware) {
	mux.Handle("GET /me", requireAuth(http.HandlerFunc(h.GetMe)))
	mux.Handle("DELETE /me", requireAuth(http.HandlerFunc(h.DeleteMe)))
}

func (h *MeHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	id, ok := UserID(r.Context())
	if !ok {
		h.invalidToken(w, r)
		return
	}

	user, err := h.users.FindUser(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}

	out := toClientUser(user)
	response.JSON(w, data[*apiclientmodel.User]{Data: &out}, http.StatusOK)
}

func (h *MeHandler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	id, ok := UserID(r.Context())
	if !ok {
		h.invalidToken(w, r)
		return
	}

	if err := h.users.DeleteUser(r.Context(), id); err != nil {
		h.fail(w, r, err)
		return
	}

	h.NoContent(w)
}

// fail turns "the token's user no longer exists" into 401: the caller's
// credential is stale, not the resource missing.
func (h *MeHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, domain.ErrUserNotFound) {
		h.invalidToken(w, r)
		return
	}
	h.Next(w, r, err)
}

func (h *MeHandler) invalidToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
	h.Next(w, r, domain.ErrInvalidToken)
}
