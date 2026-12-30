package sso

import (
	"app/models"
	"app/services"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/session"
	"go.laravel.com/web"
)

func buildSSOUserMeta(info *UserInfo) map[string]any {
	return map[string]any{
		"ssoSub":         info.Sub,
		"ssoRole":        info.Role,
		"ssoStatus":      info.Status,
		"ssoPermissions": info.Permissions,
	}
}

func saveProfile(
	ctx context.Context,
	user *models.User,
	name string,
	now time.Time,
) error {
	if user.Profile == nil {
		profile := models.Profile{
			ID:          uuid.New(),
			UserID:      user.ID,
			FirstName:   "",
			LastName:    "",
			DisplayName: name,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		if err := db.Table("base_entity.profiles").Insert(ctx, db.Values{
			"id":           profile.ID,
			"user_id":      profile.UserID,
			"first_name":   profile.FirstName,
			"last_name":    profile.LastName,
			"display_name": profile.DisplayName,
			"meta":         db.JSON[map[string]any]{V: map[string]any{}},
			"created_at":   now,
			"updated_at":   now,
		}); err != nil {
			return err
		}

		user.Profile = &profile
		return nil
	}

	if _, err := db.Table("base_entity.profiles").
		WhereEq("user_id", user.ID).
		Update(ctx, db.Values{
			"display_name": name,
			"updated_at":   now,
		}); err != nil {
		return err
	}

	user.Profile.DisplayName = name
	user.Profile.UpdatedAt = now

	return nil
}

func mergeMeta(
	current db.JSON[map[string]any],
	incoming map[string]any,
) db.JSON[map[string]any] {
	result := make(map[string]any)

	for key, value := range current.V {
		result[key] = value
	}

	for key, value := range incoming {
		result[key] = value
	}

	return db.JSON[map[string]any]{
		V: result,
	}
}

func syncSSOUser(
	ctx context.Context,
	info *UserInfo,
	ssoConfig services.SSO,
) (*models.User, error) {
	const centralSSOIssuer = "central-sso"

	if info == nil {
		return nil, errors.New("SSO user info is nil")
	}

	email := strings.ToLower(strings.TrimSpace(info.Email))
	if email == "" {
		return nil, errors.New("SSO user email is empty")
	}

	subject := strings.TrimSpace(info.Sub)
	if subject == "" {
		return nil, errors.New("SSO user subject is empty")
	}

	name := strings.TrimSpace(info.Name)
	if name == "" {
		name = email
	}

	issuer := strings.TrimRight(ssoConfig.Issuer, "/")
	if issuer == "" {
		return nil, errors.New("SSO issuer is not configured")
	}

	now := time.Now()
	ssoMeta := buildSSOUserMeta(info)

	var localUser models.User

	err := db.Transaction(ctx, func(ctx context.Context) error {

		// 1. Find identity by issuer + subject.

		identity, err := db.Table("base_entity.user_identities").
			WhereEq("issuer", issuer).
			WhereEq("subject", subject).
			First[models.UserIdentity](ctx)

		if err == nil {
			// Identity exists: load linked user.
			localUser, err = db.Table("base_entity.users").
				WhereEq("id", identity.UserID).
				First[models.User](ctx)

			if err != nil {
				return err
			}

			if localUser.ID == uuid.Nil {
				return errors.New("SSO identity has no linked local user")
			}

			// Load user profile.

			profile, err := db.Table("base_entity.profiles").
				WhereEq("user_id", localUser.ID).
				First[models.Profile](ctx)

			if err != nil {
				if !db.IsNotFound(err) {
					return err
				}
			} else {
				localUser.Profile = &profile
			}

			// Update user metadata.

			meta := mergeMeta(
				localUser.Meta,
				ssoMeta,
			)

			if _, err := db.Table("base_entity.users").
				WhereEq("id", localUser.ID).
				Update(ctx, db.Values{
					"email":         email,
					"last_login_at": now,
					"meta":          db.JSON[map[string]any](meta),
					"updated_at":    now,
				}); err != nil {
				return err
			}

			localUser.Email = email
			localUser.LastLoginAt = &now

			// Update or create profile.

			if err := saveProfile(ctx, &localUser, name, now); err != nil {
				return err
			}

			// Update identity authentication timestamp.

			if _, err := db.Table("base_entity.user_identities").
				WhereEq("id", identity.ID).
				Update(ctx, db.Values{
					"last_authenticated_at": now,
					"provider":              centralSSOIssuer,
					"updated_at":            now,
				}); err != nil {
				return err
			}

			return nil
		}

		// If identity query failed for any reason other than not found,
		// stop the transaction.

		if !db.IsNotFound(err) {
			return err
		}

		// 2. Identity does not exist.
		// Find local user by email.

		localUser, err = db.Table("base_entity.users").
			WhereRaw("LOWER(email) = LOWER(?)", email).
			First[models.User](ctx)

		if err != nil && !db.IsNotFound(err) {
			return err
		}

		// 3. Create local user if it does not exist.

		if db.IsNotFound(err) {

			localUser = models.User{
				ID:          uuid.New(),
				Email:       email,
				Status:      models.UserStatusActive,
				LastLoginAt: &now,
			}

			if err := db.Table("base_entity.users").Insert(ctx, db.Values{
				"id":            localUser.ID,
				"email":         localUser.Email,
				"status":        localUser.Status,
				"last_login_at": now,
				"meta":          db.JSON[map[string]any]{V: ssoMeta},
				"created_at":    now,
				"updated_at":    now,
			}); err != nil {
				return err
			}

			localUser.Meta = db.JSON[map[string]any]{V: ssoMeta}

			if err := saveProfile(ctx, &localUser, name, now); err != nil {
				return err
			}

		} else {

			// 4. Existing local user: update SSO metadata.

			meta := mergeMeta(
				localUser.Meta,
				ssoMeta,
			)

			if _, err := db.Table("base_entity.users").
				WhereEq("id", localUser.ID).
				Update(ctx, db.Values{
					"email":         email,
					"last_login_at": now,
					"meta":          db.JSON[map[string]any](meta),
					"updated_at":    now,
				}); err != nil {
				return err
			}

			localUser.Email = email
			localUser.LastLoginAt = &now
			localUser.Meta = db.JSON[map[string]any](meta)

			// Load existing profile.

			profile, err := db.Table("base_entity.profiles").
				WhereEq("user_id", localUser.ID).
				First[models.Profile](ctx)

			if err != nil && !db.IsNotFound(err) {
				return err
			}

			if err == nil {
				localUser.Profile = &profile
			}

			if err := saveProfile(ctx, &localUser, name, now); err != nil {
				return err
			}
		}

		// 5. Create SSO identity.

		identity = models.UserIdentity{
			ID:                  uuid.New(),
			UserID:              localUser.ID,
			Issuer:              issuer,
			Subject:             subject,
			Provider:            centralSSOIssuer,
			LastAuthenticatedAt: &now,
		}

		if err := db.Table("base_entity.user_identities").Insert(ctx, db.Values{
			"id":                    identity.ID,
			"user_id":               identity.UserID,
			"issuer":                identity.Issuer,
			"subject":               identity.Subject,
			"provider":              identity.Provider,
			"last_authenticated_at": now,
			"created_at":            now,
			"updated_at":            now,
		}); err != nil {
			return fmt.Errorf("failed to create SSO user identity: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to sync SSO user: %w", err)
	}

	return &localUser, nil
}

// GET /api/auth/login?return_to=/dashboard
// Login initiates the SSO authentication flow.
//
// @Summary      Initiate SSO login
// @Description  Generates PKCE credentials and a CSRF-protected state, stores temporary authentication data in the session, and redirects the user to the central SSO authorization endpoint.
// @Tags         auth
// @Produce      json
// @Param        return_to query string false "Frontend path to redirect to after successful authentication" example(/dashboard)
// @Success      302 {string} string "Redirect to the central SSO authorization endpoint"
// @Failure      500 {object} AuthErrorResponse "Failed to generate PKCE, state, or save session"
// @Router       /api/auth/login [get]
func Login(r *web.Request) *web.Response {
	svc := services.From(r)

	var query LoginQuery
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	verifier, challenge, err := GeneratePKCE()
	if err != nil {
		return web.Fail(err)
	}

	state, err := GenerateState()
	if err != nil {
		return web.Fail(err)
	}

	returnTo := strings.TrimSpace(query.ReturnTo)
	if returnTo != "" && (!strings.HasPrefix(returnTo, "/") || strings.HasPrefix(returnTo, "//")) {
		returnTo = ""
	}

	// session, ok := FromSession(r.Session())
	// if !ok {
	// 	return web.Fail(errors.New("failed get sso session"))
	// }
	// session.SSOState = state
	// session.SSOVerifier = verifier
	// session.ReturnTo = returnTo

	// Start a fresh session ID before OAuth flow.
	r.Session().Regenerate()
	data := &SessionData{
		SSOState:    state,
		SSOVerifier: verifier,
		ReturnTo:    returnTo,
	}
	r.Session().Put(SessionKey, data)

	return web.Redirect(BuildAuthorizeURL(&svc.SSO, state, challenge))

	// i, err := cache.Add(r, "laravel-go-app:test:sso", "HelloWorld I LOVE GO", time.Minute*5)
	// fmt.Println("i ====>", i)
	// if err != nil {
	// 	return web.Fail(err)
	// }

}

// GET /api/auth/callback?code=...&state=...
// Callback handles the authorization response from the central SSO provider.
//
// @Summary      Handle SSO callback
// @Description  Validates the authorization state, exchanges the authorization code for tokens, retrieves the user's profile, and creates a local authenticated session.
// @Tags         auth
// @Produce      json
// @Param        code query string false "Authorization code returned by the SSO provider" example(authorization_code)
// @Param        state query string false "State parameter used to validate the authentication request" example(random_state)
// @Param        error query string false "SSO authorization error" example(access_denied)
// @Param        error_description query string false "Human-readable authorization error description"
// @Success      302 {string} string "Redirect to the frontend after authentication"
// @Failure      302 {string} string "Redirect to the frontend login page with an error"
// @Router       /api/auth/callback [get]
func Callback(r *web.Request) *web.Response {
	svc := services.From(r)

	var query CallbackQuery
	if err := r.QueryInto(&query); err != nil {
		return web.Redirect(svc.SSO.FrontendURL + "/login?error=invalid_callback")
	}

	code := query.Code
	state := query.State
	errParam := query.Error
	errDesc := query.ErrorDescription
	frontend := svc.SSO.FrontendURL

	if errParam != "" {
		msg := errDesc
		if msg == "" {
			msg = errParam
		}
		return web.Redirect(frontend + "/login?error=" + url.QueryEscape(msg))
	}

	sessionData, ok := FromSession(r.Session())
	if !ok || sessionData.SSOState == "" || sessionData.SSOState != state || code == "" {
		return web.Redirect(frontend + "/login?error=invalid_state")
	}

	token, err := ExchangeCode(r, &svc.SSO, code, sessionData.SSOVerifier)
	if err != nil {
		log.Printf("Callback.ExchangeCode ==> %v\n", err)
		clearSSOTemp(r.Session(), sessionData)
		return web.Redirect(frontend + "/login?error=sso_failed-1")
	}

	profile, err := GetUserInfo(r, &svc.SSO, token.AccessToken)
	if err != nil {
		log.Printf("Callback.GetUserInfo ==> %v\n", err)
		clearSSOTemp(r.Session(), sessionData)
		return web.Redirect(frontend + "/login?error=sso_failed-2")
	}

	log.Printf("SSO User authenticated:")
	log.Printf("User ID: %s", profile.Sub)
	log.Printf("Email: %s", profile.Email)
	log.Printf("Name: %s", profile.Name)
	log.Printf("Role: %s", profile.Role)
	log.Printf("Permissions: %+v", profile.Permissions)
	log.Printf("Status: %s", profile.Status)
	log.Printf("------------------------------")

	// Validate central SSO account status.
	if profile.Status != "active" {
		clearSSOTemp(r.Session(), sessionData)
		return web.Redirect(frontend + "/login?error=account_inactive")
	}

	// Synchronize central SSO user with local database.
	localUser, err := syncSSOUser(
		r,
		profile,
		svc.SSO,
	)
	if err != nil {
		log.Printf("failed to synchronize SSO user: %v\n", err)
		clearSSOTemp(r.Session(), sessionData)
		return web.Redirect(frontend + "/login?error=user_sync_failed")
	}

	// Respect local account restrictions.
	if localUser.Status != models.UserStatusActive {
		clearSSOTemp(r.Session(), sessionData)
		return web.Redirect(frontend + "/login?error=account_inactive")
	}

	displayName := localUser.Email
	if localUser.Profile != nil && localUser.Profile.DisplayName != "" {
		displayName = localUser.Profile.DisplayName
	}
	// Create local authenticated session.
	sessionData.User = &SessionUser{
		ID:          localUser.ID.String(),
		SSOSubject:  profile.Sub,
		Email:       localUser.Email,
		Name:        displayName,
		Role:        profile.Role,
		Permissions: profile.Permissions,
		Status:      string(localUser.Status),
	}

	sessionData.AccessToken = token.AccessToken
	sessionData.TokenExpiresAt = time.Now().UnixMilli() + token.ExpiresIn*1000
	sessionData.SSOState = ""
	sessionData.SSOVerifier = ""
	returnTo := sessionData.ReturnTo
	sessionData.ReturnTo = ""

	r.Session().Put(SessionKey, sessionData)

	if returnTo == "" || !strings.HasPrefix(returnTo, "/") {
		returnTo = svc.SSO.AfterLoginPath
	}

	return web.Redirect(frontend + returnTo)
}

// GET /api/auth/me
// Me returns the currently authenticated user's profile.
//
// @Summary      Get current authenticated user
// @Description  Returns the user profile stored in the local session. Requires a valid session cookie.
// @Tags         auth
// @Produce      json
// @Security     CookieAuth
// @Success      200 {object} MeResponse
// @Failure      401 {object} AuthErrorResponse "User is not authenticated"
// @Router       /api/auth/me [get]
func Me(r *web.Request) *web.Response {
	sessionData, ok := FromSession(r.Session())
	if !ok || sessionData.User == nil || sessionData == nil {
		return web.JSON(map[string]any{
			"success": false,
			"message": "authenticated required!",
		}).WithStatus(http.StatusUnauthorized)
	}
	context, ok := FromContext(r)
	if !ok {
		return web.JSON(map[string]any{
			"success": false,
			"message": "authenticated required!!",
		}).WithStatus(http.StatusUnauthorized)
	}
	context2, ok := r.Value(authUserKey{}).(*SessionUser)
	if !ok {
		return web.JSON(map[string]any{
			"success": false,
			"message": "authenticated required!!",
		}).WithStatus(http.StatusUnauthorized)
	}

	return web.JSON(map[string]any{
		"success":       true,
		"authenticated": true,
		"user":          sessionData.User,
		"session":       sessionData,
		"context":       context,
		"context2":      context2,
	})
}

// POST /api/auth/logout
// Logout destroys the current local authentication session.
//
// @Summary      Logout current user
// @Description  Destroys the current session and clears the session cookie.
// @Tags         auth
// @Produce      json
// @Security     CookieAuth
// @Success      200 {object} LogoutResponse
// @Router       /api/auth/logout [post]
func Logout(r *web.Request) *web.Response {
	r.Session().Invalidate()
	val := r.Session().Get(SessionKey)
	return web.JSON(map[string]any{
		"success": true,
		"user":    val,
	})
}

// GET /api/auth/introspect
// Introspect validates the access token associated with the current session.
//
// @Summary      Introspect current SSO access token
// @Description  Validates the SSO access token stored in the authenticated local session by calling the central SSO introspection endpoint.
// @Tags         auth
// @Produce      json
// @Security     CookieAuth
// @Success      200 {object} IntrospectResponse
// @Failure      401 {object} AuthErrorResponse "User is not authenticated or access token is missing"
// @Failure      502 {object} AuthErrorResponse "Central SSO introspection request failed"
// @Router       /api/auth/introspect [get]
func IntrospectHandler(r *web.Request) *web.Response {
	sessionData, ok := FromSession(r.Session())
	if !ok || sessionData.User == nil || sessionData == nil {
		return web.JSON(map[string]any{
			"success": false,
			"message": "authenticated required!",
		}).WithStatus(http.StatusUnauthorized)
	}

	svc := services.From(r)
	result, err := Introspect(r, &svc.SSO, sessionData.AccessToken)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result)
}

func clearSSOTemp(session *session.Session, data *SessionData) {
	data.SSOState = ""
	data.SSOVerifier = ""
	data.ReturnTo = ""
	session.Put(SessionKey, data)
}
