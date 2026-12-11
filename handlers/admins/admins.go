package admins

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/rules"
	"app/services"
)

type Input struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	BusinessID int64  `json:"business_id"`
	RoleID     int64  `json:"role_id"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required.Message("Nama lengkap wajib diisi."), rule.Max(255).Message("Nama maksimal 255 karakter.")), rule.Field(&f.Email, rule.Required.Message("Email wajib diisi."), rule.Email.Message("Format email belum benar."), rules.UniqueEmail), rule.Field(&f.BusinessID, rule.Required))
}

func Store(r *web.Request) *web.Response {
	if denied := respond.UnlessSuperAdmin(r); denied != nil {
		return denied
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("admin.create", 0, 0)); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Access.CreateAdmin(r, f.Name, f.Email, f.BusinessID, f.RoleID); err != nil {
		return respond.Error(r, err)
	}
	return respond.Team(r, f.BusinessID, "Admin "+f.Name+" berhasil ditambahkan.")
}
