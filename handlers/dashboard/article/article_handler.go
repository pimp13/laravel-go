package article

import (
	"app/models"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type ArticleCategoryRow struct {
	ArticleID uuid.UUID `json:"article_id"`
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
}

func RenderAllPage(r *web.Request) *web.Response {
	articles, err := db.
		Table("web.articles").
		OrderByDesc("created_at").
		Get[models.Article](r)

	if err != nil {
		return web.Fail(err)
	}

	// Collect article IDs
	articleIDs := make([]uuid.UUID, len(articles))

	for i, article := range articles {
		articleIDs[i] = article.ID
	}

	// Fetch all article categories
	categories := make([]ArticleCategoryRow, 0)

	if len(articleIDs) > 0 {
		categories, err = db.
			Table("web.article_categories as ac").
			Join(
				"web.categories as c",
				"c.id",
				"=",
				"ac.category_id",
			).
			WhereIn("ac.article_id", articleIDs).
			Select(
				"ac.article_id",
				"c.id",
				"c.title",
				"c.slug",
			).
			Get[ArticleCategoryRow](r)

		if err != nil {
			return web.Fail(err)
		}
	}

	// Group categories by article ID
	categoryMap := make(map[uuid.UUID][]ArticleCategoryRow)

	for _, category := range categories {
		categoryMap[category.ArticleID] = append(
			categoryMap[category.ArticleID],
			category,
		)
	}

	// Build response
	type ArticleWithCategories struct {
		models.Article
		Categories []ArticleCategoryRow `json:"categories"`
	}

	result := make([]ArticleWithCategories, len(articles))

	for i, article := range articles {
		result[i] = ArticleWithCategories{
			Article:    article,
			Categories: categoryMap[article.ID],
		}

		if result[i].Categories == nil {
			result[i].Categories = []ArticleCategoryRow{}
		}
	}

	return inertia.Render("dashboard/article/index", inertia.Props{
		"articles": result,
	})
}
