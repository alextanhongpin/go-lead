// Package usecasemock provides hand-written mocks for the usecase package.
// Set the Func fields a test needs; calling an unset one fails with
// ErrNotImplemented so a test never passes by accident.
package usecasemock

import (
	"context"
	"errors"

	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
)

var ErrNotImplemented = errors.New("usecasemock: not implemented")

// UserUsecase mocks *usecase.UserUsecase.
type UserUsecase struct {
	CreateUserFunc func(ctx context.Context, req usecase.CreateUserRequest) (*domain.User, error)
	FindUserFunc   func(ctx context.Context, id int64) (*domain.User, error)
	DeleteUserFunc func(ctx context.Context, id int64) error
}

func (m *UserUsecase) CreateUser(ctx context.Context, req usecase.CreateUserRequest) (*domain.User, error) {
	if m.CreateUserFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.CreateUserFunc(ctx, req)
}

func (m *UserUsecase) FindUser(ctx context.Context, id int64) (*domain.User, error) {
	if m.FindUserFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.FindUserFunc(ctx, id)
}

func (m *UserUsecase) DeleteUser(ctx context.Context, id int64) error {
	if m.DeleteUserFunc == nil {
		return ErrNotImplemented
	}
	return m.DeleteUserFunc(ctx, id)
}

var _ usecase.UserCreator = (*UserUsecase)(nil)

// UserRepository mocks usecase.UserRepository.
type UserRepository struct {
	CreateUserFunc             func(ctx context.Context, username, email, passwordHash string) (*domain.User, error)
	FindUserFunc               func(ctx context.Context, id int64) (*domain.User, error)
	FindCredentialsByEmailFunc func(ctx context.Context, email string) (int64, string, error)
	DeleteUserFunc             func(ctx context.Context, id int64) error
}

var (
	_ usecase.UserRepository        = (*UserRepository)(nil)
	_ usecase.CredentialsRepository = (*UserRepository)(nil)
)

func (m *UserRepository) CreateUser(ctx context.Context, username, email, passwordHash string) (*domain.User, error) {
	if m.CreateUserFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.CreateUserFunc(ctx, username, email, passwordHash)
}

func (m *UserRepository) FindUser(ctx context.Context, id int64) (*domain.User, error) {
	if m.FindUserFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.FindUserFunc(ctx, id)
}

func (m *UserRepository) FindCredentialsByEmail(ctx context.Context, email string) (int64, string, error) {
	if m.FindCredentialsByEmailFunc == nil {
		return 0, "", ErrNotImplemented
	}
	return m.FindCredentialsByEmailFunc(ctx, email)
}

func (m *UserRepository) DeleteUser(ctx context.Context, id int64) error {
	if m.DeleteUserFunc == nil {
		return ErrNotImplemented
	}
	return m.DeleteUserFunc(ctx, id)
}
