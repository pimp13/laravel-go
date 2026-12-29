package dashboard

import (
	"app/handlers/sso"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	// user := r.User[models.User]()
	// categories, err := db.Table("categories").Get[models.Category](r.Context())
	// if err != nil {
	// 	return web.Fail(err)
	// }
	userSession := r.Session().Get(sso.SessionKey)
	// inertia.Flash(r, "message", "User created successfully!")
	return inertia.Render("dashboard/Wall", inertia.Props{
		// "auth":       user,
		// "categories": categories,
		"cardText":    "Hello World!!",
		"userSession": userSession,
	})
}
