package usercontext

import (
	"context"
	"strconv"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/hedgehog-pm/authzed-codegen/pkg/authz"
)

type userIDKey struct{}

func WithUserID(ctx context.Context, userID int) context.Context {
	ctx = authz.WithSubject(ctx, contracts.User(strconv.Itoa(userID)))

	return context.WithValue(ctx, userIDKey{}, userID)
}

func UserID(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKey{}).(int)

	return userID, ok
}
