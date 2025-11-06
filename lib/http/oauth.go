package http

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/Dekr0/miniauth/lib/context"
	"github.com/Dekr0/miniauth/lib/crypto"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

const GitHubProvider = "github"

func HandleOAuthLogin(
	ctx        *context.Context,
	githubConf *oauth2.Config,
) HandlerFuncWithErr {
	return func(w http.ResponseWriter, r *http.Request) *HTTPError {
		provider := r.PathValue("provider")

		base := &url.URL{}
		if ctx.Debug {
			base.Scheme = "http"
		} else {
			base.Scheme = "https"
		}
		base.Host = r.Host
		base = base.JoinPath("login", "oauth", provider, "callback")

		switch provider {
		case GitHubProvider:
			conf := &oauth2.Config{
				ClientID: githubConf.ClientID,
				ClientSecret: githubConf.ClientSecret,
				RedirectURL: base.String(),
				Scopes: []string{"email", "user"},
				Endpoint: github.Endpoint,
			}

			randomState := crypto.GenerateRandomState(32)

			rurl := conf.AuthCodeURL(randomState, oauth2.AccessTypeOffline)

			http.SetCookie(w, &http.Cookie{
				Name: "github_oauth_state", 
				Value: randomState,
				Path: "/",
				MaxAge: 60, // in second
				Secure: !ctx.Debug,
				HttpOnly: true, // Forbids JavaScript from accessing the cookie
				SameSite: http.SameSiteLaxMode,
			})

			http.Redirect(w, r, rurl, http.StatusTemporaryRedirect)
			
			return nil
		default:
			return &HTTPError{
				http.StatusBadRequest,
				fmt.Sprintf("invalid oauth provider: %s", provider),
				"invalid oauth provider",
			}
		}
	}
}

func HandleOAuthCallback(
	ctx        *context.Context,
	githubConf *oauth2.Config,
) HandlerFuncWithErr {
	return func(w http.ResponseWriter, r *http.Request) *HTTPError {
		provider := r.PathValue("provider")
		switch provider {
		case GitHubProvider:
		default:
			return &HTTPError{
				http.StatusBadRequest,
				fmt.Sprintf("invalid oauth provider: %s", provider),
				"invalid oauth provider",
			}
		}
		return nil
	}
}

func HandleGitHubOAuthCallback(
	w           http.ResponseWriter,
	r          *http.Request,
	ctx        *context.Context,
	githubConf *oauth2.Config,
) *HTTPError {
	expectState, err := r.Cookie("github_oauth_state")
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return &HTTPError{
				http.StatusBadRequest,
				fmt.Sprintf("cookie(\"github_oauth_state\"): %v", err),
				"oauth flow error",
			}
		}
		return &HTTPError{
			http.StatusInternalServerError,
			fmt.Sprintf("cookie(\"github_oauth_state\"): %v", err),
			"unexpected oauth flow error",
		}
	}

	// This query parameter contains the access code. Access code is 
	// required to get the access token.
	query := r.URL.Query()
	code := query.Get("code")

	recvState := query.Get("state")

	if code == "" {
		return &HTTPError{
			http.StatusBadRequest,
			fmt.Sprintf("get github oauth access code: %v", err),
			"oauth flow error",
		}
	}
	if expectState.Value == "" {
		return &HTTPError{
			http.StatusBadRequest,
			"expected github oauth state is an empty string",
			"oauth flow error",
		}
	}
	if recvState == "" {
		return &HTTPError{
			http.StatusBadRequest,
			"received github oauth state is an empty string",
			"oauth flow error",
		}
	}

	// Make sure OAuth state token sent back (response) from a OAuth 
	// provider is equal to OAuth state stored in the redirect request 
	// from the HTTP server, given that cookie is not tamped
	if expectState.Value != recvState {
		return &HTTPError{
			http.StatusBadRequest,
			fmt.Sprintf(
				"expected github oauth state (%s) does not equal to received github oauth state (%s)",
				expectState, recvState,
			),
			"oauth flow error",
		}
	}

	conf := oauth2.Config{
		ClientID: githubConf.ClientID,
		ClientSecret: githubConf.ClientSecret,
		Scopes: []string{"user"},
		RedirectURL: "",
		Endpoint: github.Endpoint,
	}
	// Exchange the OAuth `code` for an `access token`.
	tokens, err := conf.Exchange(ctx.Ctx, code)
	if err != nil {
		return &HTTPError{
			http.StatusBadRequest,
			fmt.Sprintf(
				"exchange github oauth access token with github oauth access code: %v",
				err,
			),
			"oauth flow error",
		}
	}

	client := conf.Client(ctx.Ctx, tokens)
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return &HTTPError{
			http.StatusInternalServerError,
			fmt.Sprintf("get github user information: %v", err),
			"oauth flow error",
		}
	}
	defer resp.Body.Close()

	type GitHubUserResponse struct {
		Id    uint   `json:"id"`
		Login string `json:"login"`
	}

	var decodedResp GitHubUserResponse
	if err := DecodeJSON(r, &decodedResp); err != nil {
		return &HTTPError{
			http.StatusInternalServerError,
			fmt.Sprintf("decode github user information response: %v", err),
			"internal server error",
		}
	}

	
	if _, err := w.Write(body); err != nil {
		return &HTTPError{
			http.StatusInternalServerError,
			fmt.Sprintf("write response of %s: %v", r.URL.Path, err),
			"internal server error",
		}
	}

	return nil
}

func AddOAuthRoutes(
	ctx        *context.Context,
	logger     *slog.Logger,
	logErr      bool,
	middleware  Middleware,
	withErr     WithErr,
	githubConf *oauth2.Config,
	mux        *http.ServeMux,
) {
	mux.Handle(
		"GET /login/oauth/{provider}", 
		middleware(withErr(HandleOAuthLogin(ctx, githubConf))),
	)

	mux.Handle(
		"GET /login/oauth/{provider}/callback",
		middleware(withErr(HandleOAuthCallback(ctx, githubConf))),
	)
}
