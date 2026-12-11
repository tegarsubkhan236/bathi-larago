package adminoutlets

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/services"
)

type Input struct {
	Email      string `json:"email"`
	BusinessID int64  `json:"business_id"`
	OutletID   int64  `json:"outlet_id"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required.Message("Pilih admin."), rule.Email), rule.Field(&f.BusinessID, rule.Required), rule.Field(&f.OutletID, rule.Required.Message("Pilih outlet.")))
}

func Store(r *web.Request) *web.Response {
	if denied := respond.UnlessSuperAdmin(r); denied != nil {
		return denied
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("admin.assign", 0, 0)); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Access.AssignAdminOutlet(r, f.Email, f.BusinessID, f.OutletID); err != nil {
		return respond.Error(r, err)
	}
	return respond.Team(r, f.BusinessID, "Akses outlet admin berhasil ditambahkan.")
}
