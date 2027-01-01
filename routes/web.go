package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/dashboard/article"
	"app/handlers/dashboard/category"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/sso"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/about", func(r *web.Request) *web.Response {
		return inertia.Render("About", inertia.Props{})
	})

	route.Prefix("my").Group(func(mr *routing.Router) {
		mr.Get("/", func(r *web.Request) *web.Response {
			return inertia.Render("About", inertia.Props{"testProp": "Hello prop sended az go be react js"})
		})
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)

		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	// خروج
	route.Post("/logout", sessions.Destroy).Name("logout")

	// صفحات محافظت‌شده
	// Middleware(auth.Authenticate{})
	route.Prefix("dashboard").Middleware(sso.RequireAuth{
		CheckSSO: true,
	}).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("dashboard")
		route.Get("/category", category.Show)
		route.Get("/article", article.RenderAllPage)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
