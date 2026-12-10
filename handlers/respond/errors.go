package respond

import (
	"errors"

	"go.laravel.com/web"

	"app/services"
)

func Error(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrBadInput):
		return web.Abort(400)
	case errors.Is(err, services.ErrForbidden):
		return web.Abort(403)
	case errors.Is(err, services.ErrNotFound):
		return web.Abort(404)
	case errors.Is(err, services.ErrInvalid):
		return web.Abort(422)
	default:
		return web.Fail(err)
	}
}
