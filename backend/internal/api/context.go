package api

import (
	"context"
	"net/http"
)

type ctxKey int

const playerIDKey ctxKey = 0

func withPlayerIDContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, playerIDKey, id)
}

func playerID(r *http.Request) string {
	if id, ok := r.Context().Value(playerIDKey).(string); ok {
		return id
	}
	return ""
}
