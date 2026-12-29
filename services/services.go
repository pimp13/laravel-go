package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Session Session
	SSO     SSO
}

type Session struct {
	Secret string
}

type SSO struct {
	Issuer       string
	ClientID     string
	ClientSecret string

	RedirectURI   string
	AuthorizeURL  string
	TokenURL      string
	UserInfoURL   string
	IntrospectURL string

	Scope string

	FrontendURL     string
	AfterLoginPath  string
	AfterLogoutPath string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Session: Session{
			Secret: env.Require("APP_SESSION_SECRET"),
		},

		SSO: SSO{
			Issuer:       env.Require("SSO_ISSUER"),
			ClientID:     env.Require("SSO_CLIENT_ID"),
			ClientSecret: env.Require("SSO_CLIENT_SECRET"),

			RedirectURI:   env.Require("SSO_REDIRECT_URI"),
			AuthorizeURL:  env.Require("SSO_AUTHORIZE_URL"),
			TokenURL:      env.Require("SSO_TOKEN_URL"),
			UserInfoURL:   env.Require("SSO_USERINFO_URL"),
			IntrospectURL: env.Require("SSO_INTROSPECT_URL"),

			Scope: env.String("SSO_SCOPE", "openid profile email"),

			FrontendURL:     env.Require("FRONTEND_URL"),
			AfterLoginPath:  env.String("AFTER_LOGIN_PATH", "/dashboard"),
			AfterLogoutPath: env.String("AFTER_LOGOUT_PATH", "/"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
