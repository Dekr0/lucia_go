package http

import (
	"fmt"
	"log/slog"
	"net/http"
)

type HTTPError struct {
	Code           uint16
	InternalDetail string
	Detail         string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s", e.Detail)
}

type HandlerFuncWithErr = func(http.ResponseWriter, *http.Request) *HTTPError

type HandlerWithErr struct {
	L *slog.Logger
	H  HandlerFuncWithErr
}

func (h *HandlerWithErr) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h.H(w, r); err != nil {
		http.Error(w, err.Detail, int(err.Code))
		if h.L != nil {
			h.L.Error(err.InternalDetail, 
				"code",   err.Code,
				"method", r.Method,
				"url",    r.URL.String(),
			)
		}
	}
}

type WithErr func(h HandlerFuncWithErr) *HandlerWithErr

func NewWithErr(l *slog.Logger) WithErr {
	return func(h HandlerFuncWithErr) *HandlerWithErr {
		return &HandlerWithErr{l, h}
	}
}
