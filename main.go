package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/Dekr0/miniauth/lib/context"
	_http "github.com/Dekr0/miniauth/lib/http"
	"golang.org/x/oauth2"
)

func main() {
	var ctx context.Context
	context.Default(&ctx)
	ctx.Debug = true

	logger := slog.New(
		slog.NewTextHandler(
			os.Stderr, 
			&slog.HandlerOptions{
				AddSource: true,
				Level: slog.LevelDebug,
			},
		),
	)

	template := _http.NewTemplate()
	githubConf := oauth2.Config{
		ClientID: "Ov23liXa8qldKJ5RiDDc",
		ClientSecret: "8cb30780e7920b2fa55323ef92d3a48aa8d9e393",
	}

	mux := _http.NewServer(
		&ctx,
		logger,
		true,
		slog.LevelDebug,
		template,
		&githubConf,
	)

	if err := http.ListenAndServe(":8000", mux); err != nil {
		ctx.Logger.Error(fmt.Sprintf("listen and server: %v", err))
	}
}
