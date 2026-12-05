package routes

import (
	"app/models"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("test").Group(func(tr *routing.Router) {
		tr.Get("/v1", testHandler)
	})

}

func testHandler(r *web.Request) *web.Response {
	// pass := "12345678"
	// hash, err := hash.Make(r.Context(), pass)
	// if err != nil {
	// 	return web.Fail(err)
	// }
	// if err := db.Table("users").Insert(r.Context(), db.Values{
	// 	"name":     "Pouya",
	// 	"email":    "pouya@example.com",
	// 	"password": hash,
	// 	"created_at": time.Now(),
	// 	"updated_at": time.Now(),
	// }); err != nil {
	// 	return web.Fail(err)
	// }
	// return web.JSON(map[string]any{"message": "user created", "ok": true})

	users, err := db.Table("users").Get[models.User](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
