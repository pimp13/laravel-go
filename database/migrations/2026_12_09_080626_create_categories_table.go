package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	err := schema.Create(ctx, "web.categories", func(table *schema.Blueprint) {
		table.UUID("id").Primary()

		// table.ForeignUUID("parent_id").
		// 	Nullable().
		// 	References("web.categories").
		// 	CascadeOnDelete()
		table.UUID("parent_id").Nullable()

		table.String("title").Length(255)
		table.String("slug").Length(255).Unique()
		table.Text("description").Nullable()
		table.Boolean("is_active").Default(false).Index()

		table.Timestamps()
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		ALTER TABLE web.categories
		ADD CONSTRAINT categories_parent_id_foreign
		FOREIGN KEY (parent_id)
		REFERENCES web.categories(id)
		ON DELETE CASCADE
	`)

	return err
}
