package users

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	query, _ := r.Query[struct {
		BusinessID int64 `json:"business_id"`
	}]()
	actor := models.CurrentUser(r)
	workspace, err := services.From(r).Dashboard.View(r, actor, query.BusinessID)
	if err != nil {
		return respond.Error(r, err)
	}
	if !canManageTeam(workspace) {
		return web.Abort(403)
	}
	entries := []services.UserEntry{}
	if query.BusinessID > 0 {
		if entries, err = services.From(r).Users.List(r, actor, query.BusinessID); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Users/Index", inertia.Props{
		"workspace":  workspace,
		"users":      entries,
		"outlets":    orEmpty(workspace["outlets"]),
		"adminRoles": orEmpty(workspace["adminRoles"]),
		"staffRoles": orEmpty(workspace["staffRoles"]),
	})
}

type UpdateInput struct {
	BusinessID int64  `json:"business_id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	RoleID     int64  `json:"role_id"`
	OutletID   int64  `json:"outlet_id"`
	IsActive   bool   `json:"is_active"`
}

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BusinessID, rule.Required),
		rule.Field(&f.Name, rule.Required.Message("Nama lengkap wajib diisi."), rule.Max(255).Message("Nama maksimal 255 karakter.")),
		rule.Field(&f.Email, rule.Required.Message("Email wajib diisi."), rule.Email.Message("Format email belum benar.")),
		rule.Field(&f.RoleID, rule.Required.Message("Pilih peran pengguna.")),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Abort(404)
	}
	f, err := r.Validate[UpdateInput]()
	if err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r)
	entry, err := services.From(r).Users.Find(r, actor, f.BusinessID, id)
	if err != nil {
		return respond.Error(r, err)
	}
	if denied := authorizeChange(r, f, entry); denied != nil {
		return denied
	}
	taken, err := services.From(r).Users.EmailTaken(r, f.Email, entry.ID)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Back().WithError("email", "Email ini sudah dipakai akun lain.").WithInput()
	}
	changes := services.UserChanges{Name: f.Name, Email: f.Email, RoleID: f.RoleID, OutletID: f.OutletID, IsActive: f.IsActive}
	if err := services.From(r).Users.Update(r, f.BusinessID, entry, changes); errors.Is(err, services.ErrInvalid) {
		return web.Back().WithError("role_id", "Peran atau outlet tidak sesuai untuk pengguna ini.").WithInput()
	} else if err != nil {
		return respond.Error(r, err)
	}
	return respond.Team(r, f.BusinessID, "Perubahan data "+f.Name+" tersimpan.")
}

func authorizeChange(r *web.Request, f UpdateInput, entry services.UserEntry) *web.Response {
	permit := services.From(r).Authorization.Permit
	if entry.IsAdmin {
		if denied := respond.UnlessSuperAdmin(r); denied != nil {
			return denied
		}
		if err := auth.Authorize(r, permit("admin.create", 0, 0)); err != nil {
			return web.Abort(403)
		}
		return nil
	}
	for _, outletID := range []int64{entry.OutletID, f.OutletID} {
		if err := auth.Authorize(r, permit("staff.create", f.BusinessID, outletID)); err != nil {
			return web.Abort(403)
		}
	}
	return nil
}

func canManageTeam(workspace map[string]any) bool {
	isAdmin, _ := workspace["isAdmin"].(bool)
	can, _ := workspace["can"].(map[string]bool)
	return isAdmin && (can["admin.create"] || can["admin.assign"] || can["staff.create"])
}

func orEmpty(value any) any {
	if value == nil {
		return []any{}
	}
	return value
}
