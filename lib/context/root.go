package context

import (
	"context"
	"log/slog"
)

// Inspired by Odin's implicit context
type Context struct {
	Ctx       context.Context
	Logger   *slog.Logger
	Debug     bool
	UserData  any
}

func Default(in *Context) {
	in.Ctx = context.Background()
	in.Debug = false
	in.Logger = slog.Default()
	in.UserData = nil
}
