package adapter_test

import (
	"context"
	"sync"
	"testing"

	"github.com/alextanhongpin/go-lead/adapter"
	"github.com/go-openapi/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func newHasher() *adapter.PasswordHasher {
	h, err := adapter.NewPasswordHasher(bcrypt.MinCost, adapter.DefaultHashConcurrency)
	if err != nil {
		panic(err)
	}
	return h
}

func TestPasswordHasher(t *testing.T) {
	h := newHasher()
	ctx := t.Context()
	is := assert.New(t)

	hash, err := h.Hash(ctx, "s3cr3t-pass")
	is.NoError(err)

	ok, err := h.Compare(ctx, string(hash), "s3cr3t-pass")
	is.NoError(err)
	is.True(ok)

	ok, err = h.Compare(ctx, string(hash), "other-pass")
	is.NoError(err)
	is.False(ok, "mismatch is not an error")

	ok, err = h.Compare(ctx, "not-a-hash", "s3cr3t-pass")
	is.NoError(err)
	is.False(ok, "malformed hash is a mismatch")

	is.NoError(h.CompareDummy(ctx, "s3cr3t-pass"))
}

func TestPasswordHasherHonoursContext(t *testing.T) {
	h, err := adapter.NewPasswordHasher(bcrypt.MinCost, 1)
	assert.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// With the slot taken and the context done, the call must not block.
	h2 := h
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			// Either path is fine: a free slot hashes, a taken one returns the
			// context's error. Neither may hang.
			_, _ = h2.Hash(ctx, "s3cr3t-pass")
		})
	}
	wg.Wait()
}
