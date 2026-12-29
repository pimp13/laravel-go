package models

import (
	"time"

	"github.com/google/uuid"

	"go.laravel.com/db"
)

type Profile struct {
	ID uuid.UUID `json:"id" db:",default"`

	UserID uuid.UUID `json:"user_id"`

	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	DisplayName string `json:"display_name"`

	AvatarURL   *string `json:"avatar_url,omitzero"`
	PhoneNumber *string `json:"phone_number,omitzero"`
	Bio         *string `json:"bio,omitzero"`

	Meta db.JSON[map[string]any] `json:"meta" db:",default"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Profile) TableName() string {
	return "base_entity.profiles"
}
