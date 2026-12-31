package storage_test

import (
	"context"
	"strings"
	"testing"

	"github.com/alextanhongpin/dbtx/testing/dbtest"
	"github.com/alextanhongpin/go-lead/db/storage"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/go-openapi/testify/assert"
)

func TestUserRepository(t *testing.T) {
	repo := storage.NewPostgres(dbtest.DB(t))
	ctx := t.Context()
	is := assert.New(t)

	user, err := repo.CreateUser(ctx, "john", "john@mail.com", "hash")
	is.NoError(err)
	is.Equal("john", user.Username)
	is.NotZero(user.ID)
	is.False(user.CreatedAt.IsZero())

	_, err = repo.CreateUser(ctx, "john", "other@mail.com", "hash")
	is.ErrorIs(err, domain.ErrUserExists, "duplicate username")
	_, err = repo.CreateUser(ctx, "jane", "john@mail.com", "hash")
	is.ErrorIs(err, domain.ErrUserExists, "duplicate email")

	found, err := repo.FindUser(ctx, user.ID)
	is.NoError(err)
	is.Equal(user, found)

	is.NoError(repo.DeleteUser(ctx, user.ID))
	is.ErrorIs(repo.DeleteUser(ctx, user.ID), domain.ErrUserNotFound)
	_, err = repo.FindUser(ctx, user.ID)
	is.ErrorIs(err, domain.ErrUserNotFound)
}

func TestUserRepositoryFindCredentialsByEmail(t *testing.T) {
	repo := storage.NewPostgres(dbtest.DB(t))
	ctx := t.Context()
	is := assert.New(t)

	user, err := repo.CreateUser(ctx, "creds", "Creds@Mail.com", "the-hash")
	if !is.NoError(err) {
		return
	}
	t.Cleanup(func() { _ = repo.DeleteUser(context.WithoutCancel(ctx), user.ID) })

	for _, email := range []string{"Creds@Mail.com", "creds@mail.com", "CREDS@MAIL.COM"} {
		id, hash, err := repo.FindCredentialsByEmail(ctx, email)
		is.NoError(err, email)
		is.Equal(user.ID, id, email)
		is.Equal("the-hash", hash, email)
	}

	_, _, err = repo.FindCredentialsByEmail(ctx, "nobody@mail.com")
	is.ErrorIs(err, domain.ErrUserNotFound)
}

func TestUserRepositoryCaseInsensitiveUnique(t *testing.T) {
	repo := storage.NewPostgres(dbtest.DB(t))
	ctx := t.Context()

	type user struct{ username, email string }
	tests := map[string]struct {
		first, second user
	}{
		"username": {
			first:  user{"John", "john.ci@mail.com"},
			second: user{"john", "other.ci@mail.com"},
		},
		"email": {
			first:  user{"alice", "A@x.com"},
			second: user{"bob", "a@x.com"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			is := assert.New(t)

			u, err := repo.CreateUser(ctx, tc.first.username, tc.first.email, "hash")
			if !is.NoError(err) {
				return
			}
			t.Cleanup(func() { _ = repo.DeleteUser(context.WithoutCancel(ctx), u.ID) })

			_, err = repo.CreateUser(ctx, tc.second.username, tc.second.email, "hash")
			is.ErrorIs(err, domain.ErrUserExists)
		})
	}
}

func TestUserRepositoryCheckConstraints(t *testing.T) {
	repo := storage.NewPostgres(dbtest.DB(t))
	ctx := t.Context()
	is := assert.New(t)

	_, err := repo.CreateUser(ctx, "", "empty.username@mail.com", "hash")
	is.ErrorIs(err, domain.ErrInvalidUsername, "empty username")
	_, err = repo.CreateUser(ctx, strings.Repeat("a", 33), "long.username@mail.com", "hash")
	is.ErrorIs(err, domain.ErrInvalidUsername, "username over 32 characters")
	_, err = repo.CreateUser(ctx, "blankemail", " ", "hash")
	is.ErrorIs(err, domain.ErrInvalidEmail, "blank email")

	u, err := repo.CreateUser(ctx, strings.Repeat("a", 32), "max.username@mail.com", "hash")
	if is.NoError(err, "username of exactly 32 characters") {
		is.NoError(repo.DeleteUser(ctx, u.ID))
	}
}
