package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	categories, err := db.Table("categories").Get[models.Category](r.Context())
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "message", "User created successfully!")
	return inertia.Render("dashboard/Wall", inertia.Props{
		"name":       user.Name,
		"auth":       user,
		"categories": categories,
		"cardText":   "Hello World!!",
	})
}
