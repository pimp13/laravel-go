package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()

		table.ForeignID("parent_id").
			Nullable().
			References("categories").
			CascadeOnDelete()

		table.String("title")
		table.String("slug").Unique()
		table.Text("description").Nullable()

		table.Timestamps()
	})
}
