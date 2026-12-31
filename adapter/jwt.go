package adapter

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/alextanhongpin/core/http/auth"
	"github.com/alextanhongpin/go-lead/domain"
	"github.com/golang-jwt/jwt/v5"
)

const (
	// TokenIssuerName is the `iss` claim of every token this service issues; the
	// api middleware rejects tokens with a different issuer.
	TokenIssuerName = "go-lead"
	// TokenType is the token_type reported with every token.
	TokenType = "Bearer"

	MinSecretLength = 32
	DefaultTokenTTL = 15 * time.Minute
	MaxTokenTTL     = 24 * time.Hour
)

// JWTIssuer issues HS256 JWTs: sub is the decimal user id, and iss, iat, nbf
// and exp are always set. Now is the clock; tests replace it.
type JWTIssuer struct {
	secret []byte
	ttl    time.Duration
	Now    func() time.Time
}

// NewJWTIssuer checks secret is at least MinSecretLength bytes and ttl is in
// (0, MaxTokenTTL].
func NewJWTIssuer(secret []byte, ttl time.Duration) (*JWTIssuer, error) {
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("JWT secret must be at least %d bytes, got %d", MinSecretLength, len(secret))
	}
	if ttl <= 0 || ttl > MaxTokenTTL {
		return nil, fmt.Errorf("JWT TTL must be greater than 0 and at most %s, got %s", MaxTokenTTL, ttl)
	}
	return &JWTIssuer{secret: secret, ttl: ttl, Now: time.Now}, nil
}

// Issue signs a token for userID.
func (i *JWTIssuer) Issue(userID int64) (*domain.Token, error) {
	if userID <= 0 {
		return nil, errors.New("adapter: token user id must be positive")
	}
	now := i.Now()
	claims := auth.Claims{
		Subject:   strconv.FormatInt(userID, 10),
		Issuer:    TokenIssuerName,
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
	}
	signed, err := auth.NewJWT(i.secret).SignWithCustomClaims(claims)
	if err != nil {
		return nil, err
	}
	return &domain.Token{
		AccessToken: signed,
		TokenType:   TokenType,
		ExpiresIn:   int64(i.ttl / time.Second),
	}, nil
}
