package auth

import "context"

type contextKey string

const userKey contextKey = "user"

func WithUser(ctx context.Context, sub string) context.Context {
	return context.WithValue(ctx, userKey, sub)
}

func User(ctx context.Context) string {
	v, _ := ctx.Value(userKey).(string)
	return v
}
