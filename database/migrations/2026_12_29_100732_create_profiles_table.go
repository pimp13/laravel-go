package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createProfilesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "base_entity.profiles", func(table *schema.Blueprint) {
		// Primary Key
		table.UUID("id").Primary()

		// User Relation
		table.ForeignUUID("user_id").
			Unique().
			References("base_entity.users").
			CascadeOnDelete()

		// Personal Information
		table.String("first_name").Length(100)
		table.String("last_name").Length(100)
		table.String("display_name").Length(200)

		// Optional Information
		table.Text("avatar_url").Nullable()
		table.String("phone_number").Length(30).Nullable()
		table.Text("bio").Nullable()

		// Metadata
		table.JSONB("meta").Default("{}")

		// Timestamps
		table.Timestamps()
	}); err != nil {
		return err
	}

	// PostgreSQL UUID default
	_, err := db.Exec(ctx, `
		ALTER TABLE base_entity.profiles
		ALTER COLUMN id SET DEFAULT gen_random_uuid()
	`)

	return err
}
