package adapter

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

// DefaultHashConcurrency is how many bcrypt operations may run at once.
// bcrypt at the default cost costs roughly 50-100 ms of CPU, and signup and
// login are public, so unbounded concurrency would let a burst of requests
// starve the process.
const DefaultHashConcurrency = 4

// PasswordHasher hashes and checks passwords with bcrypt, running at most a
// fixed number of operations at a time. Callers waiting for a slot give up
// when their context is done.
type PasswordHasher struct {
	cost int
	sem  chan struct{}
	// dummy is a valid hash at the same cost, compared against when no user
	// matched so a login takes as long whether or not the account exists.
	dummy []byte
}

// NewPasswordHasher returns a hasher using bcrypt cost and allowing
// maxConcurrent simultaneous operations (at least 1). It spends one bcrypt
// hash computing the dummy hash.
func NewPasswordHasher(cost, maxConcurrent int) (*PasswordHasher, error) {
	maxConcurrent = max(maxConcurrent, 1)
	dummy, err := bcrypt.GenerateFromPassword([]byte("dummy-password-never-matches"), cost)
	if err != nil {
		return nil, err
	}
	return &PasswordHasher{
		cost:  cost,
		sem:   make(chan struct{}, maxConcurrent),
		dummy: dummy,
	}, nil
}

func (h *PasswordHasher) acquire(ctx context.Context) error {
	select {
	case h.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *PasswordHasher) release() { <-h.sem }

// Hash returns the bcrypt hash of password.
func (h *PasswordHasher) Hash(ctx context.Context, password string) ([]byte, error) {
	if err := h.acquire(ctx); err != nil {
		return nil, err
	}
	defer h.release()
	return bcrypt.GenerateFromPassword([]byte(password), h.cost)
}

// Compare reports whether password matches hash. A mismatch or a malformed
// hash is (false, nil); the error is only ever the context's.
func (h *PasswordHasher) Compare(ctx context.Context, hash, password string) (bool, error) {
	if err := h.acquire(ctx); err != nil {
		return false, err
	}
	defer h.release()
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil, nil
}

// CompareDummy does the work of Compare against a hash nothing matches, and
// always returns false.
func (h *PasswordHasher) CompareDummy(ctx context.Context, password string) error {
	_, err := h.Compare(ctx, string(h.dummy), password)
	return err
}
