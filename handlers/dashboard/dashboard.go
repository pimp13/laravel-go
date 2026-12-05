package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	return inertia.Render("Dashboard", inertia.Props{
		"name": user.Name,
		"auth": user,
	})
}
