package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/version"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version.Show)
}
