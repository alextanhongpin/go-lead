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

var (
	_ api.UserUsecase = (*usecase.UserUsecase)(nil)
	_ api.UserUsecase = (*usecasemock.UserUsecase)(nil)
)

func meMux(uc api.UserUsecase) *http.ServeMux {
	mux := http.NewServeMux()
	api.NewMeHandler(uc, nil).Register(mux, requireAuth())
	return mux
}

func TestGetMe(t *testing.T) {
	uc := &usecasemock.UserUsecase{
		FindUserFunc: func(_ context.Context, id int64) (*domain.User, error) {
			if id == john.ID {
				return &john, nil
			}
			return nil, domain.ErrUserNotFound
		},
	}

	t.Run("found", func(t *testing.T) {
		rec := do(t, meMux(uc), http.MethodGet, "/me", "", bearer(t, john.ID))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("user deleted after the token was issued", func(t *testing.T) {
		rec := do(t, meMux(uc), http.MethodGet, "/me", "", bearer(t, 2))

		is := assert.New(t)
		is.Equal(http.StatusUnauthorized, rec.Code)
		is.Contains(rec.Body.String(), "auth/invalid_token")
		is.NotEmpty(rec.Header().Get("WWW-Authenticate"))
	})

	t.Run("missing token", func(t *testing.T) {
		uc := &usecasemock.UserUsecase{} // Must not be reached.
		rec := do(t, meMux(uc), http.MethodGet, "/me", "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestDeleteMe(t *testing.T) {
	var gotID int64
	uc := &usecasemock.UserUsecase{
		DeleteUserFunc: func(_ context.Context, id int64) error {
			gotID = id
			if id == john.ID {
				return nil
			}
			return domain.ErrUserNotFound
		},
	}

	t.Run("deleted", func(t *testing.T) {
		rec := do(t, meMux(uc), http.MethodDelete, "/me", "", bearer(t, john.ID))

		is := assert.New(t)
		is.Equal(http.StatusNoContent, rec.Code)
		is.Equal(john.ID, gotID, "deletes the caller, taken from the token")
	})

	t.Run("already deleted", func(t *testing.T) {
		rec := do(t, meMux(uc), http.MethodDelete, "/me", "", bearer(t, 2))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("missing token", func(t *testing.T) {
		uc := &usecasemock.UserUsecase{} // Must not be reached.
		rec := do(t, meMux(uc), http.MethodDelete, "/me", "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}
