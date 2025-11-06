package http

import (
	"log/slog"
	"net/http"

	"github.com/Dekr0/miniauth/lib/context"
	"golang.org/x/oauth2"
)

func NewServer(
	ctx        *context.Context,
	logger     *slog.Logger,
	logErr      bool,
	lv          slog.Level,
	template   *Template,
	githubConf *oauth2.Config,
) (mux http.Handler) {
	mux = http.NewServeMux()

	withErr := NewWithErr(logger)

	middleware := NewTrafficLogger(ctx.Ctx, logger, lv)

	AddAPIRoutes(
		ctx,
		logger,
		logErr,
		middleware,
		mux.(*http.ServeMux),
	)
	AddOAuthRoutes(
		ctx,
		logger,
		logErr,
		middleware,
		withErr,
		githubConf,
		mux.(*http.ServeMux),
	)
	AddPageRoutes(
		ctx,
		logger,
		logErr,
		template,
		middleware, 
		withErr,
		mux.(*http.ServeMux),
	)

	return
}
