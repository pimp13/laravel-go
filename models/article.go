package models

import (
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

type ArticleStatus string

const (
	ArticleStatusDraft     ArticleStatus = "draft"
	ArticleStatusPublished ArticleStatus = "published"
	ArticleStatusArchived  ArticleStatus = "archived"
)

type Article struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Content
	Title      string  `json:"title"`
	Slug       string  `json:"slug"`
	Excerpt    *string `json:"excerpt,omitempty"`
	Content    string  `json:"content"`
	CoverImage *string `json:"cover_image,omitempty"`

	// Publishing
	Status      ArticleStatus `json:"status" db:",default"`
	PublishedAt *time.Time    `json:"published_at,omitempty"`

	// Statistics
	ViewCount int64 `json:"view_count" db:",default"`

	// Author
	AuthorID uuid.UUID `json:"author_id"`
	Author   *User     `json:"author,omitempty" model:"belongs_to"`

	// SEO
	MetaTitle       *string `json:"meta_title,omitempty"`
	MetaDescription *string `json:"meta_description,omitempty"`

	// Metadata
	Meta db.JSON[map[string]any] `json:"meta" db:",default"`

	// Relationships
	Categories []Category `json:"categories,omitzero" model:"belongs_to_many,table=web.article_categories,parent_column=article_id,related_column=category_id"`
}

func (Article) TableName() string {
	return "web.articles"
}

func (a Article) IsPublished() bool {
	return a.Status == ArticleStatusPublished && a.PublishedAt != nil
}
