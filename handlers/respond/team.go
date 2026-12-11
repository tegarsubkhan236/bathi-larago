package respond

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Team(r *web.Request, businessID int64, message string) *web.Response {
	inertia.Flash(r, "success", message)
	return web.Redirect(fmt.Sprintf("/users?business_id=%d", businessID))
}
