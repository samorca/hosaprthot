package properties

import (
	"context"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type listUserContextKey struct{}

func WithListUserID(ctx context.Context, userID identifiers.ID) context.Context {
	return context.WithValue(ctx, listUserContextKey{}, userID)
}

func ListUserIDFromContext(ctx context.Context) (identifiers.ID, bool) {
	userID, ok := ctx.Value(listUserContextKey{}).(identifiers.ID)
	return userID, ok && !userID.IsZero()
}
