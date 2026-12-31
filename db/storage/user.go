package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/alextanhongpin/go-lead/db/postgres"
	"github.com/alextanhongpin/go-lead/domain"
)

func (p *Postgres) CreateUser(ctx context.Context, username, email, passwordHash string) (*domain.User, error) {
	u, err := p.db(ctx).CreateUser(ctx, postgres.CreateUserParams{
		Username: username,
		Email:    email,
		Password: passwordHash,
	})
	if err != nil {
		return nil, mapUserError(err)
	}

	return toUser(u), nil
}

// mapUserError translates constraint violations on app.users into domain
// errors. The usecase validates input first, so check violations only fire
// when that validation is bypassed or drifts from the schema.
func mapUserError(err error) error {
	switch {
	case IsUniqueViolation(err):
		// users_lower_username_key, users_lower_email_key
		return domain.ErrUserExists
	case IsCheckViolation(err):
		switch ConstraintName(err) {
		case "users_username_length_check":
			return domain.ErrInvalidUsername
		case "users_email_not_empty_check":
			return domain.ErrInvalidEmail
		}
	}
	return err
}

func (p *Postgres) FindUser(ctx context.Context, id int64) (*domain.User, error) {
	u, err := p.db(ctx).FindUser(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return toUser(u), nil
}

// FindCredentialsByEmail matches email case-insensitively. It is the only
// method that returns a password hash, and the hash goes no further than the
// auth usecase.
func (p *Postgres) FindCredentialsByEmail(ctx context.Context, email string) (int64, string, error) {
	row, err := p.db(ctx).FindUserCredentialsByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", domain.ErrUserNotFound
	}
	if err != nil {
		return 0, "", err
	}

	return row.ID, row.Password, nil
}

func (p *Postgres) DeleteUser(ctx context.Context, id int64) error {
	n, err := p.db(ctx).DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

// toUser maps a row to the domain model. The password hash is dropped here so
// it can never reach a response.
func toUser(u *postgres.AppUser) *domain.User {
	return &domain.User{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
