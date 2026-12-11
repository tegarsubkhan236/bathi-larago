package staff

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
	BusinessID int64  `json:"business_id"`
	OutletID   int64  `json:"outlet_id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	RoleID     int64  `json:"role_id"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BusinessID, rule.Required), rule.Field(&f.OutletID, rule.Required.Message("Pilih outlet tempat staff bekerja.")), rule.Field(&f.Name, rule.Required.Message("Nama lengkap wajib diisi."), rule.Max(255).Message("Nama maksimal 255 karakter.")), rule.Field(&f.Email, rule.Required.Message("Email wajib diisi."), rule.Email.Message("Format email belum benar."), rules.UniqueEmail), rule.Field(&f.RoleID, rule.Required.Message("Pilih peran staff.")))
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := services.From(r).Access.Business(r, f.BusinessID); err != nil {
		return respond.Error(r, err)
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("staff.create", f.BusinessID, f.OutletID)); err != nil {
		return web.Abort(404)
	}
	if err := services.From(r).Access.CreateStaff(r, f.BusinessID, f.OutletID, f.Name, f.Email, f.RoleID); err != nil {
		return respond.Error(r, err)
	}
	return respond.Team(r, f.BusinessID, "Staff "+f.Name+" berhasil ditambahkan.")
}
