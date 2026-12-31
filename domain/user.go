package domain

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type User struct {
	ID        int64
	Username  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

const (
	MaxUsernameLength = 32
	MinPasswordLength = 8
	// MaxPasswordLength is bcrypt's input limit: it ignores bytes past 72.
	MaxPasswordLength = 72
)

// ValidateUsername checks that username is non-empty and within MaxUsernameLength runes.
func ValidateUsername(username string) (string, error) {
	username = strings.TrimSpace(username)
	// Count runes, not bytes, to match char_length in the database.
	if username == "" || utf8.RuneCountInString(username) > MaxUsernameLength {
		return "", ErrInvalidUsername
	}
	return username, nil
}

// ValidateEmail checks that email is a valid single email address.
func ValidateEmail(email string) (string, error) {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", ErrInvalidEmail
	}
	return strings.ToLower(email), nil
}

// ValidatePassword checks that password length is between MinPasswordLength and MaxPasswordLength bytes.
func ValidatePassword(password string) error {
	// bcrypt ignores bytes past 72, so cap it to avoid silently truncating.
	if len(password) < MinPasswordLength || len(password) > MaxPasswordLength {
		return ErrInvalidPassword
	}
	return nil
}
