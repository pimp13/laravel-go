package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUserIdentitiesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "base_entity.user_identities", func(table *schema.Blueprint) {
		// Primary Key
		table.UUID("id").Primary()

		// User Relation
		table.ForeignUUID("user_id").
			References("base_entity.users").
			CascadeOnDelete()

		// SSO Identity
		table.String("issuer").Length(500)
		table.String("subject").Length(255)

		// Provider
		table.String("provider").
			Length(100).
			Default("central-sso")

		// Authentication
		table.Timestamp("last_authenticated_at").Nullable()

		// Timestamps
		table.Timestamps()

		// Composite Unique Index
		table.Unique("issuer", "subject").
			Name("ux_user_identity_subject")

		table.Index("user_id")
	}); err != nil {
		return err
	}

	// PostgreSQL UUID default
	_, err := db.Exec(ctx, `
		ALTER TABLE base_entity.user_identities
		ALTER COLUMN id SET DEFAULT gen_random_uuid()
	`)

	return err
}
