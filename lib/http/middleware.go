package http

import (
	"math/rand"
	"context"
	"log/slog"
	"net/http"
)

type Middleware = func(http.Handler) http.Handler

func NewTrafficLogger(
	ctx     context.Context,
	logger *slog.Logger,
	lv      slog.Level,
) Middleware {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := rand.Int63()

			logger.Log(ctx, lv, "Handling request", 
				"request_id",  id, 
				"url", r.URL.String(),
				"method", r.Method,
			)

			h.ServeHTTP(w, r)

			logger.Log(ctx, lv, "Handled request",
				"request_id",     id,
				"url",    r.URL.String(),
				"method", r.Method,
			)
		})
	}
}
