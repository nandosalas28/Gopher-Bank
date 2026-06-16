package middleware

import (
	"context"
	"gopher-bank/src/shared"
	"net/http"
	"time"
)

func WithMetadata(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		traceId := shared.GenerateId()
		startTime := time.Now()

		ctx := context.WithValue(r.Context(), shared.TraceIdKey, traceId)
		ctx = context.WithValue(ctx, shared.StartTimeKey, startTime)

		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
