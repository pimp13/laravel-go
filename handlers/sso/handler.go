package sso

import (
	"app/models"
	"app/services"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/cache"
	"go.laravel.com/db"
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

func Login(r *web.Request) *web.Response {
	svc := services.From(r)

	i, err := cache.Add(r, "laravel-go-app:test:sso", "HelloWorld I LOVE GO", time.Minute*5)
	fmt.Println("i ====>", i)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"client_id": svc.SSO.ClientID,
	}).WithStatus(200)
}

func Callback(r *web.Request) *web.Response {
	svc := services.From(r)

	val, ok, err := cache.Get[string](r, "laravel-go-app:test:sso")
	fmt.Println("ok ====>", ok)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"client_id":   svc.SSO.FrontendURL,
		"cache_value": val,
	}).WithStatus(200)
}
