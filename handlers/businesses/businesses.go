package businesses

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
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Kind, rule.Required, rule.In(models.FoodBeverage, models.Retail)))
}

func Store(r *web.Request) *web.Response {
	if denied := respond.UnlessSuperAdmin(r); denied != nil {
		return denied
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("business.create", 0, 0)); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Access.CreateBusiness(r, f.Name, f.Kind); err != nil {
		return respond.Error(r, err)
	}
	return web.RedirectRoute("dashboard")
}
