package usecase

import (
	"context"
	"errors"
	"log/slog"

	"github.com/alextanhongpin/go-lead/domain"
)

type LoginRequest struct {
	Email    string
	Password string
}

type SignupResult struct {
	User  domain.User
	Token domain.Token
}

// CredentialsRepository looks up the data needed to check a login. It is the
// only port that exposes a password hash.
type CredentialsRepository interface {
	// FindCredentialsByEmail matches email case-insensitively and returns the
	// user's id and bcrypt hash, or domain.ErrUserNotFound.
	FindCredentialsByEmail(ctx context.Context, email string) (id int64, hash string, err error)
}

// UserCreator creates validated users; *UserUsecase satisfies it.
type UserCreator interface {
	CreateUser(ctx context.Context, req CreateUserRequest) (*domain.User, error)
}

// AuthPasswordHasher hashes and checks passwords for authentication.
type AuthPasswordHasher interface {
	PasswordHasher
	Compare(ctx context.Context, hash, password string) (bool, error)
	CompareDummy(ctx context.Context, password string) error
}

// TokenIssuer mints a bearer token for a user.
type TokenIssuer interface {
	Issue(userID int64) (*domain.Token, error)
}

type AuthUsecase struct {
	users  UserCreator
	creds  CredentialsRepository
	hasher AuthPasswordHasher
	issuer TokenIssuer
}

func NewAuthUsecase(users UserCreator, creds CredentialsRepository, hasher AuthPasswordHasher, issuer TokenIssuer) *AuthUsecase {
	return &AuthUsecase{users: users, creds: creds, hasher: hasher, issuer: issuer}
}

// Signup creates a user, validated as UserUsecase.CreateUser does, and signs
// them in.
func (uc *AuthUsecase) Signup(ctx context.Context, req CreateUserRequest) (*SignupResult, error) {
	user, err := uc.users.CreateUser(ctx, req)
	if err != nil {
		return nil, err
	}
	token, err := uc.issuer.Issue(user.ID)
	if err != nil {
		return nil, err
	}
	return &SignupResult{User: *user, Token: *token}, nil
}

// Login checks the email and password and issues a token. Every credential
// failure returns domain.ErrInvalidCredentials. When no user matches, the password is
// still compared against a dummy hash so the response time does not reveal
// whether the account exists. The outcome is logged through slog.Default (the
// email, password and token are never logged): a warn with reason
// unknown_user or wrong_password on failure, an info with the user id on
// success. The reason is for operators only; the caller always gets
// domain.ErrInvalidCredentials.
func (uc *AuthUsecase) Login(ctx context.Context, req LoginRequest) (*domain.Token, error) {
	id, hash, err := uc.creds.FindCredentialsByEmail(ctx, req.Email)
	if errors.Is(err, domain.ErrUserNotFound) {
		if err := uc.hasher.CompareDummy(ctx, req.Password); err != nil {
			return nil, err
		}
		slog.WarnContext(ctx, "login failed", "reason", "unknown_user")
		return nil, domain.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	ok, err := uc.hasher.Compare(ctx, hash, req.Password)
	if err != nil {
		return nil, err
	}
	if !ok {
		slog.WarnContext(ctx, "login failed", "reason", "wrong_password", "user_id", id)
		return nil, domain.ErrInvalidCredentials
	}
	slog.InfoContext(ctx, "login succeeded", "user_id", id)
	return uc.issuer.Issue(id)
}

var _ UserCreator = (*UserUsecase)(nil)
