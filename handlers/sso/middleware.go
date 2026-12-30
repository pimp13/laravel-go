package sso

import (
	"context"
	"log"
	"net/http"
	"time"

	"app/services"

	"go.laravel.com/session"
	"go.laravel.com/web"
)

// authUserKey is a private context key.
type authUserKey struct{}

// RequireAuth ensures that the request belongs to an authenticated user.
type RequireAuth struct {
	// CheckSSO validates the access token against the central SSO.
	// Introspection uses the existing 5-second cache.
	CheckSSO bool
}

// Handle implements Laravel Go middleware.
func (m RequireAuth) Handle(
	r *web.Request,
	next web.Next,
) *web.Response {
	// 1. Retrieve session data.
	sessionData, ok := FromSession(r.Session())

	if !ok || sessionData.User == nil || sessionData == nil {
		// return unauthorized()
		return redirectToLogin()
	}

	user := sessionData.User

	// 2. Validate local user status.
	if user.ID == "" || user.Status != "active" {
		r.Session().Invalidate()
		// return unauthorized()
		return redirectToLogin()
	}

	// 3. Validate access token.
	if sessionData.AccessToken == "" ||
		sessionData.TokenExpiresAt <= 0 ||
		time.Now().UnixMilli() >= sessionData.TokenExpiresAt {

		r.Session().Invalidate()
		// return unauthorized()
		return redirectToLogin()
	}

	// 4. Optionally validate token with central SSO.
	if m.CheckSSO {
		svc := services.From(r)

		result, err := Introspect(
			r,
			&svc.SSO,
			sessionData.AccessToken,
		)

		if err != nil {
			log.Printf(
				"RequireAuth: SSO introspection failed: %v",
				err,
			)
			// Do not treat an unavailable SSO server
			// as an unauthenticated user.
			// return web.JSON(map[string]any{
			// 	"success": false,
			// 	"message": "authentication_service_unavailable",
			// }).WithStatus(http.StatusServiceUnavailable)
			return redirectToLogin()
		}

		if result == nil || !result.Active {
			r.Session().Invalidate()
			return redirectToLogin()
		}

		if result.Sub != sessionData.User.SSOSubject {
			r.Session().Invalidate()
			return redirectToLogin()
		}

		if result.ClientID != svc.SSO.ClientID {
			r.Session().Invalidate()
			return redirectToLogin()
		}
	}

	// 5. Inject authenticated user into request context.
	ctx := context.WithValue(
		r.Context(),
		authUserKey{},
		user,
	)

	// 6. Continue to the next middleware or handler.
	return next(r.WithContext(ctx))
}

// FromContext retrieves the authenticated user from request context.
func FromContext(ctx context.Context) (*SessionUser, bool) {
	user, ok := ctx.Value(authUserKey{}).(*SessionUser)
	return user, ok
}

// FromContext retrieves the authenticated user from request context.
func FromSession(s *session.Session) (*SessionData, bool) {
	data, ok := s.Value[*SessionData](SessionKey)
	return data, ok
}

// unauthorized returns a standardized 401 response.
func unauthorized() *web.Response {
	return web.JSON(map[string]any{
		"success": false,
		"message": "unauthenticated!!",
	}).WithStatus(http.StatusUnauthorized)
}

func redirectToLogin() *web.Response {
	return web.RedirectRoute("login")
}
