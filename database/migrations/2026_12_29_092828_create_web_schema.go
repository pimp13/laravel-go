package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createWebSchema(ctx context.Context) error {
	_, err := db.Exec(ctx, `
	CREATE SCHEMA IF NOT EXISTS web
`)
	return err
}
