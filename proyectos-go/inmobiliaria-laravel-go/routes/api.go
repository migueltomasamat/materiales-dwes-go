package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/inmuebles"
	"app/handlers/mercadobi"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(middleware.ThrottlePerMinute(60)).Group(func(route *routing.Router) {
		route.Get("/inmuebles", inmuebles.Index)
		route.Get("/inmuebles/{inmueble}", inmuebles.Show)
		route.Get("/bi/mercado", mercadobi.Resumen)

		route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
			route.Post("/inmuebles", inmuebles.Store)
			route.Delete("/inmuebles/{inmueble}", inmuebles.Destroy)
		})
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"laravel":  laravel.Version,
		"proyecto": "DAWmobiliaria Go",
	})
}
