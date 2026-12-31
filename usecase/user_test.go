package usecase_test

import (
	"context"
	"strings"
	"testing"

	"github.com/alextanhongpin/go-lead/adapter"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
	"github.com/alextanhongpin/go-lead/usecase/usecasemock"
	"github.com/go-openapi/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

// newUserUsecase uses bcrypt.MinCost so tests stay fast.
func newUserUsecase(repo usecase.UserRepository) *usecase.UserUsecase {
	return usecase.NewUserUsecase(repo, newHasher())
}

func newHasher() *adapter.PasswordHasher {
	h, err := adapter.NewPasswordHasher(bcrypt.MinCost, adapter.DefaultHashConcurrency)
	if err != nil {
		panic(err)
	}
	return h
}

func TestCreateUser(t *testing.T) {
	var gotHash string
	repo := &usecasemock.UserRepository{
		CreateUserFunc: func(_ context.Context, username, email, hash string) (*domain.User, error) {
			gotHash = hash
			return &domain.User{ID: 1, Username: username, Email: email}, nil
		},
	}

	user, err := newUserUsecase(repo).CreateUser(t.Context(), usecase.CreateUserRequest{
		Username: "  john ",
		Email:    "John@Mail.com",
		Password: "s3cr3t-pass",
	})

	is := assert.New(t)
	is.NoError(err)
	is.Equal("john", user.Username)
	is.Equal("john@mail.com", user.Email)
	is.NoError(bcrypt.CompareHashAndPassword([]byte(gotHash), []byte("s3cr3t-pass")), "stores a bcrypt hash, not the password")
}

func TestCreateUserValidation(t *testing.T) {
	valid := usecase.CreateUserRequest{Username: "john", Email: "john@mail.com", Password: "s3cr3t-pass"}

	tests := map[string]struct {
		edit func(*usecase.CreateUserRequest)
		want error
	}{
		"blank username": {func(r *usecase.CreateUserRequest) { r.Username = " " }, domain.ErrInvalidUsername},
		"bad email":      {func(r *usecase.CreateUserRequest) { r.Email = "nope" }, domain.ErrInvalidEmail},
		"named email":    {func(r *usecase.CreateUserRequest) { r.Email = "John <john@mail.com>" }, domain.ErrInvalidEmail},
		"short password": {func(r *usecase.CreateUserRequest) { r.Password = "short" }, domain.ErrInvalidPassword},
		"long username": {func(r *usecase.CreateUserRequest) {
			r.Username = strings.Repeat("a", domain.MaxUsernameLength+1)
		}, domain.ErrInvalidUsername},
		"long multibyte username": {func(r *usecase.CreateUserRequest) {
			r.Username = strings.Repeat("é", domain.MaxUsernameLength+1)
		}, domain.ErrInvalidUsername},
		"long password": {func(r *usecase.CreateUserRequest) {
			r.Password = strings.Repeat("a", domain.MaxPasswordLength+1)
		}, domain.ErrInvalidPassword},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			req := valid
			tc.edit(&req)

			// Empty mock: the repository must not be reached.
			_, err := newUserUsecase(&usecasemock.UserRepository{}).CreateUser(t.Context(), req)
			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestCreateUserLengthLimits(t *testing.T) {
	repo := &usecasemock.UserRepository{
		CreateUserFunc: func(_ context.Context, username, email, _ string) (*domain.User, error) {
			return &domain.User{ID: 1, Username: username, Email: email}, nil
		},
	}
	uc := newUserUsecase(repo)

	maxName := strings.Repeat("a", domain.MaxUsernameLength)
	tests := map[string]usecase.CreateUserRequest{
		// Surrounding spaces are trimmed before counting.
		"max username": {Username: "  " + maxName + "  ", Email: "john@mail.com", Password: "s3cr3t-pass"},
		// 32 runes but 64 bytes: the limit counts characters, not bytes.
		"max multibyte username": {Username: strings.Repeat("é", domain.MaxUsernameLength), Email: "john@mail.com", Password: "s3cr3t-pass"},
		"min password":           {Username: "john", Email: "john@mail.com", Password: strings.Repeat("a", domain.MinPasswordLength)},
		"max password":           {Username: "john", Email: "john@mail.com", Password: strings.Repeat("a", domain.MaxPasswordLength)},
	}
	for name, req := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := uc.CreateUser(t.Context(), req)
			assert.NoError(t, err)
		})
	}
}

func TestFindAndDeleteRejectNonPositiveID(t *testing.T) {
	uc := newUserUsecase(&usecasemock.UserRepository{})

	_, err := uc.FindUser(t.Context(), 0)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)
	assert.ErrorIs(t, uc.DeleteUser(t.Context(), -1), domain.ErrUserNotFound)
}
