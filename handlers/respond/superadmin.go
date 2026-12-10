package respond

import (
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// UnlessSuperAdmin returns a denial response, or nil when the current user is a super admin.
func UnlessSuperAdmin(r *web.Request) *web.Response {
	super, err := services.From(r).Authorization.IsSuperAdmin(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !super {
		return web.Abort(403)
	}
	return nil
}
