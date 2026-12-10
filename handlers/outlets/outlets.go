package outlets

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

type Input struct {
	BusinessID int64  `json:"business_id"`
	Name       string `json:"name"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BusinessID, rule.Required), rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := services.From(r).Access.Business(r, f.BusinessID); err != nil {
		return respond.Error(r, err)
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("outlet.create", f.BusinessID, 0)); err != nil {
		return web.Abort(404)
	}
	if err := services.From(r).Access.CreateOutlet(r, models.CurrentUser(r), f.BusinessID, f.Name); err != nil {
		return respond.Error(r, err)
	}
	return web.RedirectRoute("dashboard")
}
