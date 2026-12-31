// Package usecase holds application logic that sits between the HTTP
// handlers and storage. It orchestrates domain entities and defines ports.
package usecase

import (
	"context"

	"github.com/alextanhongpin/go-lead/domain"
)

type CreateUserRequest struct {
	Username string
	Email    string
	Password string
}

// PasswordHasher hashes passwords.
type PasswordHasher interface {
	Hash(ctx context.Context, password string) ([]byte, error)
}

// UserRepository persists users. Implementations must return domain.ErrUserNotFound
// and domain.ErrUserExists for missing rows and unique violations.
type UserRepository interface {
	CreateUser(ctx context.Context, username, email, passwordHash string) (*domain.User, error)
	FindUser(ctx context.Context, id int64) (*domain.User, error)
	DeleteUser(ctx context.Context, id int64) error
	CredentialsRepository
}

type UserUsecase struct {
	repo   UserRepository
	hasher PasswordHasher
}

func NewUserUsecase(repo UserRepository, hasher PasswordHasher) *UserUsecase {
	return &UserUsecase{repo: repo, hasher: hasher}
}

func (uc *UserUsecase) CreateUser(ctx context.Context, req CreateUserRequest) (*domain.User, error) {
	username, err := domain.ValidateUsername(req.Username)
	if err != nil {
		return nil, err
	}

	email, err := domain.ValidateEmail(req.Email)
	if err != nil {
		return nil, err
	}

	if err := domain.ValidatePassword(req.Password); err != nil {
		return nil, err
	}

	hash, err := uc.hasher.Hash(ctx, req.Password)
	if err != nil {
		return nil, err
	}

	return uc.repo.CreateUser(ctx, username, email, string(hash))
}

func (uc *UserUsecase) FindUser(ctx context.Context, id int64) (*domain.User, error) {
	if id <= 0 {
		return nil, domain.ErrUserNotFound
	}

	return uc.repo.FindUser(ctx, id)
}

func (uc *UserUsecase) DeleteUser(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ErrUserNotFound
	}

	return uc.repo.DeleteUser(ctx, id)
}
