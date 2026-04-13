package authctx

import (
	"context"

	"ScoringApp/internal/types"
)

type contextKey string

const (
	contextKeyUserID contextKey = "user_id"
	contextKeyPhone  contextKey = "phone"
	contextKeyRole   contextKey = "role"
)

func SetAuthContext(ctx context.Context, userID string, phone string, role types.UserRole) context.Context {
	ctx = context.WithValue(ctx, contextKeyUserID, userID)
	ctx = context.WithValue(ctx, contextKeyPhone, phone)
	ctx = context.WithValue(ctx, contextKeyRole, role)
	return ctx
}

func GetUserID(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(contextKeyUserID).(string)
	return v, ok
}

func GetPhone(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(contextKeyPhone).(string)
	return v, ok
}

func GetRole(ctx context.Context) (types.UserRole, bool) {
	v, ok := ctx.Value(contextKeyRole).(types.UserRole)
	return v, ok
}
