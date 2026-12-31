package usecase_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
	"github.com/alextanhongpin/go-lead/usecase/usecasemock"
	"github.com/go-openapi/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func fixedIssuer() *usecasemock.TokenIssuer {
	return &usecasemock.TokenIssuer{
		IssueFunc: func(id int64) (*domain.Token, error) {
			return &domain.Token{AccessToken: "token-" + strconv.FormatInt(id, 10), TokenType: "Bearer", ExpiresIn: 900}, nil
		},
	}
}

func TestSignup(t *testing.T) {
	repo := &usecasemock.UserRepository{
		CreateUserFunc: func(_ context.Context, username, email, _ string) (*domain.User, error) {
			return &domain.User{ID: 7, Username: username, Email: email}, nil
		},
	}
	hasher := newHasher()
	uc := usecase.NewAuthUsecase(usecase.NewUserUsecase(repo, hasher), repo, hasher, fixedIssuer())

	res, err := uc.Signup(t.Context(), usecase.CreateUserRequest{Username: "john", Email: "john@mail.com", Password: "s3cr3t-pass"})

	is := assert.New(t)
	is.NoError(err)
	is.Equal(int64(7), res.User.ID)
	is.Equal("token-7", res.Token.AccessToken)
}

func TestSignupFailures(t *testing.T) {
	hasher := newHasher()

	t.Run("validation", func(t *testing.T) {
		repo := &usecasemock.UserRepository{} // Must not be reached.
		uc := usecase.NewAuthUsecase(usecase.NewUserUsecase(repo, hasher), repo, hasher, &usecasemock.TokenIssuer{})
		_, err := uc.Signup(t.Context(), usecase.CreateUserRequest{Username: "john", Email: "nope", Password: "s3cr3t-pass"})
		assert.ErrorIs(t, err, domain.ErrInvalidEmail)
	})

	t.Run("exists", func(t *testing.T) {
		repo := &usecasemock.UserRepository{
			CreateUserFunc: func(context.Context, string, string, string) (*domain.User, error) {
				return nil, domain.ErrUserExists
			},
		}
		uc := usecase.NewAuthUsecase(usecase.NewUserUsecase(repo, hasher), repo, hasher, &usecasemock.TokenIssuer{})
		_, err := uc.Signup(t.Context(), usecase.CreateUserRequest{Username: "john", Email: "john@mail.com", Password: "s3cr3t-pass"})
		assert.ErrorIs(t, err, domain.ErrUserExists)
	})
}

func TestLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("s3cr3t-pass"), bcrypt.MinCost)
	assert.NoError(t, err)

	var gotEmail string
	creds := &usecasemock.CredentialsRepository{
		FindCredentialsByEmailFunc: func(_ context.Context, email string) (int64, string, error) {
			gotEmail = email
			if email == "john@mail.com" {
				return 7, string(hash), nil
			}
			return 0, "", domain.ErrUserNotFound
		},
	}
	uc := usecase.NewAuthUsecase(nil, creds, newHasher(), fixedIssuer())

	t.Run("ok", func(t *testing.T) {
		token, err := uc.Login(t.Context(), usecase.LoginRequest{Email: "john@mail.com", Password: "s3cr3t-pass"})

		is := assert.New(t)
		is.NoError(err)
		is.Equal("token-7", token.AccessToken)
		is.Equal("john@mail.com", gotEmail)
	})

	t.Run("wrong password", func(t *testing.T) {
		_, err := uc.Login(t.Context(), usecase.LoginRequest{Email: "john@mail.com", Password: "wrong-pass"})
		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	})

	t.Run("unknown email gives the same error", func(t *testing.T) {
		_, err := uc.Login(t.Context(), usecase.LoginRequest{Email: "nobody@mail.com", Password: "s3cr3t-pass"})
		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	})

	t.Run("password over 72 bytes", func(t *testing.T) {
		long := make([]byte, domain.MaxPasswordLength+1)
		_, err := uc.Login(t.Context(), usecase.LoginRequest{Email: "john@mail.com", Password: string(long)})
		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	})

	t.Run("repository failure is not masked", func(t *testing.T) {
		boom := errors.New("boom")
		uc := usecase.NewAuthUsecase(nil, &usecasemock.CredentialsRepository{
			FindCredentialsByEmailFunc: func(context.Context, string) (int64, string, error) { return 0, "", boom },
		}, newHasher(), fixedIssuer())
		_, err := uc.Login(t.Context(), usecase.LoginRequest{Email: "john@mail.com", Password: "s3cr3t-pass"})
		assert.ErrorIs(t, err, boom)
	})
}
