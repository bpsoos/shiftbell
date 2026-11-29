package accounts

import "context"

type sessionKey struct{}

func WithSession(ctx context.Context) context.Context {
	return context.WithValue(ctx, sessionKey{}, true)
}

func HasSession(ctx context.Context) bool {
	return ctx.Value(sessionKey{}) == true
}
