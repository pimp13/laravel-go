package sso

import (
	"app/services"

	"go.laravel.com/web"
)

func Login(r *web.Request) *web.Response {
	svc := services.From(r)

	return web.JSON(map[string]any{
		"client_id": svc.SSO.ClientID,
	}).WithStatus(200)
}
