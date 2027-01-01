package routes

import (
	"app/handlers/sso"
	"app/models"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Item struct {
	SKU  string `json:"sku"`
	Name string `json:"name"`
}

func (i *Item) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.SKU, rule.Required, rule.Max(255), rule.Min(3) /*model.Unique[models.Post]()*/),
		rule.Field(&i.Name, rule.Required),
	)
}

type StoreUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Age      int    `json:"age"`
	Password string `json:"password"`
}

func (f *StoreUserRequest) Rules() validation.Rules {
	fmt.Println("VALIDATION RULES CALLED")

	return validation.For(f,
		rule.Field(
			&f.Name,
			rule.Required,
			rule.Min(3),
			rule.Max(50),
		),
		rule.Field(
			&f.Email,
			rule.Required,
			rule.Email,
		),
		rule.Field(
			&f.Age,
			rule.Required,
			rule.Min(18),
			rule.Max(100),
		),
		rule.Field(
			&f.Password,
			rule.Required,
			rule.Min(8),
		),
	)
}

func ssoRoutes(route *routing.Router, cfg *config.Config) {
	route.Prefix("/auth").Group(func(a *routing.Router) {
		a.Get("/login", sso.Login)
		a.Get("/callback", sso.Callback)
		a.Get("/me", sso.Me(cfg)).Middleware(sso.RequireAuth{
			CheckSSO: true,
		})
		a.Post("/logout", sso.Logout)
		a.Get("/introspect", sso.IntrospectHandler)
	})
}

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Prefix("test").Group(func(tr *routing.Router) {
		tr.Get("/v1", testHandler)
	})

	route.Get("/test2", func(r *web.Request) *web.Response {

		// desc := "hello wirkd"
		// category := models.Category{
		// 	Title:       "hello world",
		// 	Slug:        "slug-test",
		// 	Description: &desc,
		// }
		// if err := model.Create(r, &category); err != nil {
		// 	return web.Fail(err)
		// }

		return web.JSON(map[string]any{
			"hello": "world",
			"cfg":   cfg.App,
		})

	})

	route.Post("/go", func(r *web.Request) *web.Response {

		form, err := r.Validate[StoreUserRequest]()

		fmt.Printf("FORM: %+v\n", form)
		fmt.Printf("ERROR: %v\n", err)

		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(map[string]any{
			"data2": form,
		})
	})

	route.Get("/categories", func(r *web.Request) *web.Response {
		categories, err := db.Table("categories").Get[models.Category](r.Context())
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{
			"ok":   true,
			"data": categories,
		})
	})

	ssoRoutes(route, cfg)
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
