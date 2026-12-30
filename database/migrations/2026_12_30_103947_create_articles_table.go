package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArticlesTable(ctx context.Context) error {
	return schema.Create(ctx, "web.articles", func(table *schema.Blueprint) {
		// Primary Key
		table.UUID("id").Primary()

		// Timestamps
		table.Timestamps()

		// Content
		table.String("title").Length(255).Index()
		table.String("slug").Length(255).Unique()
		table.Text("excerpt").Nullable()
		table.Text("content")
		table.String("cover_image").Length(500).Nullable()

		// Publishing
		table.Enum("status", "draft", "published", "archived").Length(20).Default("draft").Index()

		table.Timestamp("published_at").Nullable().Index()

		// Statistics
		table.BigInteger("view_count").Default(0)

		// Author
		table.ForeignUUID("author_id").
			References("base_entity.users").
			RestrictOnDelete()

		// SEO
		table.String("meta_title").Length(255).Nullable()
		table.String("meta_description").Length(500).Nullable()

		// Metadata
		table.JSONB("meta").Default("{}")
	})
}
