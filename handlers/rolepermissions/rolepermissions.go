package rolepermissions

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Input struct {
	PermissionID int64 `json:"permission_id"`
	Enabled      bool  `json:"enabled"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PermissionID, rule.Required))
}

func Update(r *web.Request) *web.Response {
	super, err := services.From(r).Authorization.IsSuperAdmin(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !super {
		return web.Abort(403)
	}
	id, err := r.PathInt("role")
	if err != nil {
		return web.Abort(404)
	}
	role, err := services.From(r).Roles.Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	if err := services.From(r).Roles.CanManagePermissions(role); err != nil {
		return web.Abort(403)
	}
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Roles.SetPermission(r, role, f.PermissionID, f.Enabled); errors.Is(err, services.ErrForbidden) {
		return web.Abort(403)
	} else if errors.Is(err, services.ErrNotFound) {
		return web.Abort(404)
	} else if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("roles.index")
}
