package usecasemock

import (
	"context"

	"github.com/alextanhongpin/go-lead/domain"
	"github.com/alextanhongpin/go-lead/usecase"
)

// AuthUsecase mocks *usecase.AuthUsecase.
type AuthUsecase struct {
	SignupFunc func(ctx context.Context, req usecase.CreateUserRequest) (*usecase.SignupResult, error)
	LoginFunc  func(ctx context.Context, req usecase.LoginRequest) (*domain.Token, error)
}

func (m *AuthUsecase) Signup(ctx context.Context, req usecase.CreateUserRequest) (*usecase.SignupResult, error) {
	if m.SignupFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.SignupFunc(ctx, req)
}

func (m *AuthUsecase) Login(ctx context.Context, req usecase.LoginRequest) (*domain.Token, error) {
	if m.LoginFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.LoginFunc(ctx, req)
}

// TokenIssuer mocks usecase.TokenIssuer.
type TokenIssuer struct {
	IssueFunc func(userID int64) (*domain.Token, error)
}

var _ usecase.TokenIssuer = (*TokenIssuer)(nil)

func (m *TokenIssuer) Issue(userID int64) (*domain.Token, error) {
	if m.IssueFunc == nil {
		return nil, ErrNotImplemented
	}
	return m.IssueFunc(userID)
}

// CredentialsRepository mocks usecase.CredentialsRepository.
type CredentialsRepository struct {
	FindCredentialsByEmailFunc func(ctx context.Context, email string) (int64, string, error)
}

var _ usecase.CredentialsRepository = (*CredentialsRepository)(nil)

func (m *CredentialsRepository) FindCredentialsByEmail(ctx context.Context, email string) (int64, string, error) {
	if m.FindCredentialsByEmailFunc == nil {
		return 0, "", ErrNotImplemented
	}
	return m.FindCredentialsByEmailFunc(ctx, email)
}
