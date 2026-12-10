package version

import (
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

func Show(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
