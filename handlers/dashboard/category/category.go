package category

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	categories, err := db.Table("categories").Get[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("dashboard/Category", inertia.Props{
		"categories": categories,
	})
}
