package http

import (
	"fmt"
	tmpl "html/template"
	"io"
	"log/slog"
	"math/rand"
	"net/http"

	"github.com/Dekr0/miniauth/lib/context"
)

type Template struct {
	Template *tmpl.Template
}

func TemplateRender(t *Template, w io.Writer, name string, data any) error {
	return t.Template.ExecuteTemplate(w, name, data)
}

func NewTemplate() *Template {
	return &Template{
		Template: tmpl.Must(tmpl.ParseGlob("views/*.html")),
	}
}

func DoNothing(w http.ResponseWriter, r *http.Request) {}

type Tick struct {
	Tick int
}

func IndexPage(t *Template) HandlerFuncWithErr {
	return func(w http.ResponseWriter, r *http.Request) *HTTPError {
		if err := TemplateRender(
			t,
			w, 
			"index.html",
			&Tick{ Tick: rand.Int(),
		}); err != nil {
			return &HTTPError{
				500, 
				fmt.Sprintf("template render index.html: %v", err),
				"page rendering error",
			}
		}
		return nil
	}
}

func AddPageRoutes(
	ctx        *context.Context,
	logger     *slog.Logger,
	logErr      bool, 
	template   *Template,
	middleware  Middleware,
	withErr     WithErr,
	mux        *http.ServeMux,
) {
	mux.Handle("/favicon.ico", http.HandlerFunc(DoNothing))
	mux.Handle("/", middleware(withErr(IndexPage(template))))
}
