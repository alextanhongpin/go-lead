package adapter_test

import (
	"testing"
	"time"

	"github.com/alextanhongpin/core/http/auth"
	"github.com/alextanhongpin/go-lead/adapter"
	"github.com/go-openapi/testify/assert"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestJWTIssuer(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	issuer, err := adapter.NewJWTIssuer(secret, 15*time.Minute)
	assert.NoError(t, err)
	issuer.Now = func() time.Time { return now }

	token, err := issuer.Issue(42)

	is := assert.New(t)
	if !is.NoError(err) {
		return
	}
	is.Equal("Bearer", token.TokenType)
	is.Equal(int64(900), token.ExpiresIn)

	claims := parseClaims(t, token.AccessToken)
	is.Equal("42", claims.Subject)
	is.Equal(adapter.TokenIssuerName, claims.Issuer)
	is.Equal(now.Unix(), claims.IssuedAt.Unix())
	is.Equal(now.Unix(), claims.NotBefore.Unix())
	is.Equal(now.Add(15*time.Minute).Unix(), claims.ExpiresAt.Unix())
}

func TestJWTIssuerRejectsBadConfig(t *testing.T) {
	_, err := adapter.NewJWTIssuer([]byte("too-short"), time.Minute)
	assert.Error(t, err, "secret under 32 bytes")
	_, err = adapter.NewJWTIssuer(secret, 0)
	assert.Error(t, err, "zero ttl")
	_, err = adapter.NewJWTIssuer(secret, adapter.MaxTokenTTL+time.Second)
	assert.Error(t, err, "ttl over 24h")
	_, err = adapter.NewJWTIssuer(secret, adapter.MaxTokenTTL)
	assert.NoError(t, err, "ttl of exactly 24h")

	issuer, _ := adapter.NewJWTIssuer(secret, time.Minute)
	_, err = issuer.Issue(0)
	assert.Error(t, err, "non-positive user id")
}

func parseClaims(t *testing.T, token string) *auth.Claims {
	t.Helper()
	j := auth.NewJWT(secret)
	j.ExpiryLeeway = 100 * 365 * 24 * time.Hour
	claims, err := j.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	return claims
}
