package roles

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	return render(r, "Roles/Index", nil)
}

func Create(r *web.Request) *web.Response {
	return render(r, "Roles/Form", nil)
}

func Edit(r *web.Request) *web.Response {
	role, denied := editableRole(r)
	if denied != nil {
		return denied
	}
	return render(r, "Roles/Form", &role)
}

type CreateInput struct {
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	PermissionIDs []int64 `json:"permission_ids"`
}

func (f *CreateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Nama peran wajib diisi."), rule.Max(100).Message("Nama peran maksimal 100 karakter.")),
		rule.Field(&f.Slug, rule.Required.Message("Kode peran wajib diisi."), rule.Max(100).Message("Kode peran maksimal 100 karakter."), rule.Regex(`^[a-z0-9_-]+$`).Message("Kode peran hanya boleh berisi huruf kecil, angka, garis bawah, atau tanda minus."), rule.Func(func(ctx context.Context, field validation.Field) error {
			exists, err := services.From(ctx).Roles.SlugExists(ctx, field.String())
			if err != nil {
				return err
			}
			if exists {
				return field.Fail("Kode peran ini sudah dipakai peran lain.")
			}
			return nil
		})),
		rule.Field(&f.PermissionIDs, rule.Max(200)),
	)
}

func Store(r *web.Request) *web.Response {
	if denied := onlySuper(r); denied != nil {
		return denied
	}
	f, err := r.Validate[CreateInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Roles.Create(r, f.Name, f.Slug, f.PermissionIDs); errors.Is(err, services.ErrInvalid) {
		return web.Abort(422)
	} else if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Peran "+strings.TrimSpace(f.Name)+" berhasil dibuat.")
	return web.RedirectRoute("roles.index")
}

type UpdateInput struct {
	Name          string  `json:"name"`
	IsActive      bool    `json:"is_active"`
	PermissionIDs []int64 `json:"permission_ids"`
}

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Nama peran wajib diisi."), rule.Max(100).Message("Nama peran maksimal 100 karakter.")),
		rule.Field(&f.PermissionIDs, rule.Max(200)),
	)
}

func Update(r *web.Request) *web.Response {
	role, denied := editableRole(r)
	if denied != nil {
		return denied
	}
	f, err := r.Validate[UpdateInput]()
	if err != nil {
		return web.Fail(err)
	}
	switch err := services.From(r).Roles.Update(r, role, f.Name, f.IsActive, f.PermissionIDs); {
	case errors.Is(err, services.ErrForbidden):
		return web.Abort(403)
	case errors.Is(err, services.ErrInvalid):
		return web.Abort(422)
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Perubahan peran "+role.Name+" tersimpan.")
	return web.RedirectRoute("roles.index")
}

func render(r *web.Request, page string, role *models.Role) *web.Response {
	if denied := onlySuper(r); denied != nil {
		return denied
	}
	list, err := services.From(r).Roles.List(r)
	if err != nil {
		return web.Fail(err)
	}
	workspace, err := services.From(r).Dashboard.View(r, models.CurrentUser(r), 0)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"roles": list.Roles, "permissions": list.Permissions, "grants": list.Grants, "workspace": workspace}
	if role != nil {
		props["role"] = role
	}
	return inertia.Render(page, props)
}

func editableRole(r *web.Request) (models.Role, *web.Response) {
	if denied := onlySuper(r); denied != nil {
		return models.Role{}, denied
	}
	id, err := r.PathInt("role")
	if err != nil {
		return models.Role{}, web.Abort(404)
	}
	role, err := services.From(r).Roles.Find(r, id)
	if err != nil {
		return role, web.Abort(404)
	}
	if err := services.From(r).Roles.CanManagePermissions(role); err != nil {
		return role, web.Abort(403)
	}
	return role, nil
}

func onlySuper(r *web.Request) *web.Response {
	super, err := services.From(r).Authorization.IsSuperAdmin(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !super {
		return web.Abort(403)
	}
	return nil
}
