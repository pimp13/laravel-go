package models

import (
	"time"

	"github.com/google/uuid"
)

type UserIdentity struct {
	ID     uuid.UUID `json:"id" db:",default"`
	UserID uuid.UUID `json:"user_id"`

	// SSO issuer URL.
	Issuer string `json:"issuer"`

	// External user ID received from SSO.
	Subject string `json:"subject"`

	// Identity provider identifier.
	Provider string `json:"provider" db:",default"`

	LastAuthenticatedAt *time.Time `json:"last_authenticated_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}

func (UserIdentity) TableName() string {
	return "base_entity.user_identities"
}
