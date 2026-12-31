package api_test

import (
	"context"
	"testing"

	"github.com/alextanhongpin/go-lead/api"
)

func TestUserID(t *testing.T) {
	if _, ok := api.UserID(context.Background()); ok {
		t.Fatal("empty context must report no user id")
	}

	ctx := api.WithUserID(context.Background(), 42)
	id, ok := api.UserID(ctx)
	if !ok || id != 42 {
		t.Fatalf("UserID = %d, %v; want 42, true", id, ok)
	}
}
