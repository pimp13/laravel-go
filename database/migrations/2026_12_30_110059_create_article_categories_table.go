package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArticleCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "web.article_categories", func(table *schema.Blueprint) {
		table.ForeignUUID("article_id").
			References("web.articles").
			CascadeOnDelete()

		table.ForeignUUID("category_id").
			References("web.categories").
			CascadeOnDelete()

		// Prevent duplicate category assignments.
		table.Unique("article_id", "category_id")

		// Reverse lookup: find articles by category.
		table.Index("category_id", "article_id")
	})
}
