package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/alextanhongpin/go-lead/api"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
	"github.com/alextanhongpin/go-lead/usecase/usecasemock"
	"github.com/go-openapi/testify/assert"
)

var _ api.AuthUsecase = (*usecase.AuthUsecase)(nil)
var _ api.AuthUsecase = (*usecasemock.AuthUsecase)(nil)

const (
	signupBody = `{"username":"john","email":"john@mail.com","password":"s3cr3t-pass"}`
	loginBody  = `{"email":"john@mail.com","password":"s3cr3t-pass"}`
)

var token = domain.Token{AccessToken: "a.b.c", TokenType: "Bearer", ExpiresIn: 900}

func authMux(uc api.AuthUsecase) *http.ServeMux {
	mux := http.NewServeMux()
	api.NewAuthHandler(uc, nil).Register(mux, api.NewRateLimiter(0))
	return mux
}

func TestSignup(t *testing.T) {
	var got usecase.CreateUserRequest
	uc := &usecasemock.AuthUsecase{
		SignupFunc: func(_ context.Context, req usecase.CreateUserRequest) (*usecase.SignupResult, error) {
			got = req
			return &usecase.SignupResult{User: john, Token: token}, nil
		},
	}

	t.Run("created", func(t *testing.T) {
		rec := do(t, authMux(uc), http.MethodPost, "/auth/signup", signupBody, nil)

		is := assert.New(t)
		is.Equal(http.StatusCreated, rec.Code)
		is.Equal("s3cr3t-pass", got.Password, "password reaches the usecase")
		is.NotContains(rec.Body.String(), "password", "password never leaves the API")
		is.Contains(rec.Body.String(), `"access_token"`)
	})

	t.Run("invalid json", func(t *testing.T) {
		rec := do(t, authMux(uc), http.MethodPost, "/auth/signup", `{`, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("conflict", func(t *testing.T) {
		uc := &usecasemock.AuthUsecase{
			SignupFunc: func(context.Context, usecase.CreateUserRequest) (*usecase.SignupResult, error) {
				return nil, domain.ErrUserExists
			},
		}
		rec := do(t, authMux(uc), http.MethodPost, "/auth/signup", signupBody, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)
	})
}

func TestLogin(t *testing.T) {
	uc := &usecasemock.AuthUsecase{
		LoginFunc: func(_ context.Context, req usecase.LoginRequest) (*domain.Token, error) {
			if req.Email == "john@mail.com" && req.Password == "s3cr3t-pass" {
				return &token, nil
			}
			return nil, domain.ErrInvalidCredentials
		},
	}

	t.Run("ok", func(t *testing.T) {
		rec := do(t, authMux(uc), http.MethodPost, "/auth/login", loginBody, nil)

		is := assert.New(t)
		is.Equal(http.StatusOK, rec.Code)
		is.Contains(rec.Body.String(), `"token_type":"Bearer"`)
	})

	t.Run("invalid credentials", func(t *testing.T) {
		rec := do(t, authMux(uc), http.MethodPost, "/auth/login", `{"email":"john@mail.com","password":"wrong"}`, nil)

		is := assert.New(t)
		is.Equal(http.StatusUnauthorized, rec.Code)
		is.Contains(rec.Body.String(), "auth/invalid_credentials")
	})

	t.Run("missing fields are a credential failure", func(t *testing.T) {
		rec := do(t, authMux(uc), http.MethodPost, "/auth/login", `{}`, nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid json", func(t *testing.T) {
		rec := do(t, authMux(uc), http.MethodPost, "/auth/login", `{`, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
