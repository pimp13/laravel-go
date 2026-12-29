package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "base_entity.users", func(table *schema.Blueprint) {
		// Primary Key
		table.UUID("id").Primary()

		// Identity
		table.String("email").Length(255)

		table.Timestamp("email_verified_at").Nullable()

		// Account Status
		table.String("status").
			Length(20).
			Default("active").
			Index()

		// Activity
		table.Timestamp("last_login_at").Nullable()

		// Metadata
		table.JSONB("meta").Default("{}")

		// Timestamps
		table.Timestamps()
	})

	if err != nil {
		return err
	}

	// Database-generated UUID
	_, err = db.Exec(ctx, `
        ALTER TABLE base_entity.users
        ALTER COLUMN id SET DEFAULT gen_random_uuid()
    `)

	return err
}
