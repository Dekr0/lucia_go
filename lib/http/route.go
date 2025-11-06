package http

import (
	"log/slog"
	"net/http"

	"github.com/Dekr0/miniauth/lib/context"
)
func AddAPIRoutes(
	ctx         *context.Context,
	logger      *slog.Logger,
	logErr       bool,
	middlewares  Middleware,
	mux         *http.ServeMux,
	// ... other dependencies that need to be injected in there
) {
}
