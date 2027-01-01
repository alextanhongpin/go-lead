// Package api implements the HTTP server for the spec in api/docs, using the
// models generated into api/gen/apiclientmodel.
package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/alextanhongpin/core/http/handler"
	"github.com/alextanhongpin/core/http/request"
	"github.com/alextanhongpin/core/http/response"
	"github.com/alextanhongpin/go-lead/api/gen/apiclientmodel"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
)

// AuthUsecase is what the auth handlers need; *usecase.AuthUsecase and
// *usecasemock.AuthUsecase both satisfy it.
type AuthUsecase interface {
	Signup(ctx context.Context, req usecase.CreateUserRequest) (*usecase.SignupResult, error)
	Login(ctx context.Context, req usecase.LoginRequest) (*domain.Token, error)
}

type AuthHandler struct {
	handler.BaseHandler
	auth AuthUsecase
}

func NewAuthHandler(auth AuthUsecase, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		BaseHandler: handler.BaseHandler{}.WithLogger(logger),
		auth:        auth,
	}
}

// Register mounts the public, rate limited routes from api/docs/paths/auth_*.yaml.
func (h *AuthHandler) Register(mux *http.ServeMux, limiter *RateLimiter) {
	mux.Handle("POST /auth/signup", limiter.Limit(signupLimit)(http.HandlerFunc(h.Signup)))
	mux.Handle("POST /auth/login", limiter.Limit(loginLimit)(http.HandlerFunc(h.Login)))
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req apiclientmodel.CreateUserRequest
	if err := request.DecodeJSON(r, &req, request.WithRequired()); err != nil {
		h.Next(w, r, errors.Join(ErrInvalidJSON, err))
		return
	}

	res, err := h.auth.Signup(r.Context(), usecase.CreateUserRequest{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		h.Next(w, r, err)
		return
	}

	out := &apiclientmodel.SignupResult{
		User:  toClientUser(&res.User),
		Token: toClientToken(&res.Token),
	}
	response.JSON(w, data[*apiclientmodel.SignupResult]{Data: out}, http.StatusCreated)
}

// Login decodes without WithRequired: a missing email or password is just
// another credential failure and gets the same 401 as a wrong password.
// Only a body that is not JSON is a 400.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req apiclientmodel.LoginRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		h.Next(w, r, errors.Join(ErrInvalidJSON, err))
		return
	}

	token, err := h.auth.Login(r.Context(), usecase.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		h.Next(w, r, err)
		return
	}

	out := toClientToken(token)
	response.JSON(w, data[*apiclientmodel.Token]{Data: &out}, http.StatusOK)
}

func toClientUser(u *domain.User) apiclientmodel.User {
	return apiclientmodel.User{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func toClientToken(t *domain.Token) apiclientmodel.Token {
	return apiclientmodel.Token{
		AccessToken: t.AccessToken,
		TokenType:   t.TokenType,
		ExpiresIn:   t.ExpiresIn,
	}
}
