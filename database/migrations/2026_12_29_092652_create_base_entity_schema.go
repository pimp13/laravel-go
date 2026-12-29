package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createBaseEntitySchema(ctx context.Context) error {
	// return schema.Create(ctx, "base_entity_schema", func(table *schema.Blueprint) {
	// 	table.ID()
	// 	table.Timestamps()
	// })
	_, err := db.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS base_entity
	`)
	return err
}
