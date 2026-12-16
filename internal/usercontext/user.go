package usercontext

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type userIDKey struct{}

func WithUserID(ctx context.Context, userID int) context.Context {
	return context.WithValue(ctx, userIDKey{}, userID)
}

func UserID(ctx context.Context) (int, error) {
	userID, ok := ctx.Value(userIDKey{}).(int)
	if !ok || userID <= 0 {
		return 0, domain.ErrUnauthorized
	}

	return userID, nil
}
