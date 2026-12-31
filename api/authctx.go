// Package api implements HTTP delivery adapters.
package api

import "context"

type authCtxKey struct{}

// WithUserID returns a copy of ctx that carries id.
func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, authCtxKey{}, id)
}

// UserID returns the id stored by WithUserID, and false if there is none.
func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(authCtxKey{}).(int64)
	return id, ok
}
