package models

import (
	"time"

	"github.com/google/uuid"
)

type Category struct {
	ID       uuid.UUID  `json:"id"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`

	Title       string  `json:"title"`
	Slug        string  `json:"slug"`
	Description *string `json:"description,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Self relationship
	Parent   *Category  `json:"parent,omitempty" model:"belongs_to"`
	Children []Category `json:"children,omitzero" model:"has_many"`

	// Many-to-Many
	Articles []Article `json:"articles,omitzero" model:"belongs_to_many,table=web.article_categories,parent_column=category_id,related_column=article_id"`
}

func (Category) TableName() string {
	return "web.categories"
}
