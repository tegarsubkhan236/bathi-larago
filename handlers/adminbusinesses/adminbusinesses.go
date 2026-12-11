package adminbusinesses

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
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required.Message("Email admin wajib diisi."), rule.Email.Message("Format email belum benar.")), rule.Field(&f.BusinessID, rule.Required))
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
	if err := services.From(r).Access.AssignAdminBusiness(r, f.Email, f.BusinessID); err != nil {
		return respond.Error(r, err)
	}
	return respond.Team(r, f.BusinessID, "Admin berhasil ditugaskan ke divisi ini.")
}
