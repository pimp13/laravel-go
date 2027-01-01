package article

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func RenderAllPage(r *web.Request) *web.Response {
	return inertia.Render("dashboard/article/index")
}
