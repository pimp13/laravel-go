package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Prefix("my").Group(func(mr *routing.Router) {
		mr.Get("/", func(r *web.Request) *web.Response {
			return inertia.Render("About", inertia.Props{"testProp": "Hello prop sended az go be react js"})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
