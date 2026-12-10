package access

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type BusinessInput struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func (f *BusinessInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Kind, rule.Required, rule.In(models.FoodBeverage, models.Retail)))
}

func StoreBusiness(r *web.Request) *web.Response {
	if denied := requireSuper(r); denied != nil {
		return denied
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("business.create", 0, 0)); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[BusinessInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Access.CreateBusiness(r, f.Name, f.Kind); err != nil {
		return failed(err)
	}
	return web.RedirectRoute("dashboard")
}

type AdminInput struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	BusinessID int64  `json:"business_id"`
	RoleID     int64  `json:"role_id"`
}

func (f *AdminInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Email, rule.Required, rule.Email, uniqueEmail), rule.Field(&f.BusinessID, rule.Required))
}

func StoreAdmin(r *web.Request) *web.Response {
	if denied := requireSuper(r); denied != nil {
		return denied
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("admin.create", 0, 0)); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[AdminInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Access.CreateAdmin(r, f.Name, f.Email, f.BusinessID, f.RoleID); err != nil {
		return failed(err)
	}
	return web.RedirectRoute("dashboard")
}

type AdminBusinessInput struct {
	Email      string `json:"email"`
	BusinessID int64  `json:"business_id"`
}

func (f *AdminBusinessInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email), rule.Field(&f.BusinessID, rule.Required))
}

func StoreAdminBusiness(r *web.Request) *web.Response {
	if denied := requireSuper(r); denied != nil {
		return denied
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("admin.assign", 0, 0)); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[AdminBusinessInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Access.AssignAdminBusiness(r, f.Email, f.BusinessID); err != nil {
		return failed(err)
	}
	return web.RedirectRoute("dashboard")
}

type AdminOutletInput struct {
	Email      string `json:"email"`
	BusinessID int64  `json:"business_id"`
	OutletID   int64  `json:"outlet_id"`
}

func (f *AdminOutletInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email), rule.Field(&f.BusinessID, rule.Required), rule.Field(&f.OutletID, rule.Required))
}

func StoreAdminOutlet(r *web.Request) *web.Response {
	if denied := requireSuper(r); denied != nil {
		return denied
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("admin.assign", 0, 0)); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[AdminOutletInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Access.AssignAdminOutlet(r, f.Email, f.BusinessID, f.OutletID); err != nil {
		return failed(err)
	}
	return web.RedirectRoute("dashboard")
}

type OutletInput struct {
	BusinessID int64  `json:"business_id"`
	Name       string `json:"name"`
}

func (f *OutletInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BusinessID, rule.Required), rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func StoreOutlet(r *web.Request) *web.Response {
	f, err := r.Validate[OutletInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := services.From(r).Access.Business(r, f.BusinessID); err != nil {
		return failed(err)
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("outlet.create", f.BusinessID, 0)); err != nil {
		return web.Abort(404)
	}
	if err := services.From(r).Access.CreateOutlet(r, models.CurrentUser(r), f.BusinessID, f.Name); err != nil {
		return failed(err)
	}
	return web.RedirectRoute("dashboard")
}

type StaffInput struct {
	BusinessID int64  `json:"business_id"`
	OutletID   int64  `json:"outlet_id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	RoleID     int64  `json:"role_id"`
}

func (f *StaffInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BusinessID, rule.Required), rule.Field(&f.OutletID, rule.Required), rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Email, rule.Required, rule.Email, uniqueEmail), rule.Field(&f.RoleID, rule.Required))
}

func StoreStaff(r *web.Request) *web.Response {
	f, err := r.Validate[StaffInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := services.From(r).Access.Business(r, f.BusinessID); err != nil {
		return failed(err)
	}
	if err := auth.Authorize(r, services.From(r).Authorization.Permit("staff.create", f.BusinessID, f.OutletID)); err != nil {
		return web.Abort(404)
	}
	if err := services.From(r).Access.CreateStaff(r, f.BusinessID, f.OutletID, f.Name, f.Email, f.RoleID); err != nil {
		return failed(err)
	}
	return web.RedirectRoute("dashboard")
}

func requireSuper(r *web.Request) *web.Response {
	super, err := services.From(r).Authorization.IsSuperAdmin(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !super {
		return web.Abort(403)
	}
	return nil
}

func failed(err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrNotFound):
		return web.Abort(404)
	case errors.Is(err, services.ErrInvalid):
		return web.Abort(422)
	case errors.Is(err, services.ErrForbidden):
		return web.Abort(403)
	default:
		return web.Fail(err)
	}
}

var uniqueEmail = rule.Func(func(ctx context.Context, field validation.Field) error {
	exists, err := services.From(ctx).Access.EmailExists(ctx, field.String())
	if err != nil {
		return err
	}
	if exists {
		return field.Fail("The :attribute has already been taken.")
	}
	return nil
})
