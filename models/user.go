package models

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
)

type User struct {
	ID uuid.UUID `json:"id" db:",default"`

	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`

	Status UserStatus `json:"status" db:",default"`

	LastLoginAt *time.Time `json:"last_login_at,omitempty"`

	Meta db.JSON[map[string]any] `json:"meta" db:",default"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-"`

	// Relations
	Profile    *Profile       `json:"profile,omitzero" model:"has_one"`
	Identities []UserIdentity `json:"-" model:"has_many"`
}

func (User) TableName() string {
	return "base_entity.users"
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
