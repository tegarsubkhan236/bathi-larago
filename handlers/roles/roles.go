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

func Index(r *web.Request) *web.Response {
	if denied := onlySuper(r); denied != nil {
		return denied
	}
	page, err := services.From(r).Roles.List(r)
	if err != nil {
		return web.Fail(err)
	}
	workspace, err := services.From(r).Dashboard.View(r, models.CurrentUser(r), 0)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Roles/Index", inertia.Props{"roles": page.Roles, "permissions": page.Permissions, "grants": page.Grants, "workspace": workspace})
}

type CreateInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (f *CreateInput) Rules() validation.Rules {
	f.Slug = strings.ToLower(strings.TrimSpace(f.Slug))
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)), rule.Field(&f.Slug, rule.Required, rule.Max(100), rule.Func(func(ctx context.Context, field validation.Field) error {
		exists, err := services.From(ctx).Roles.SlugExists(ctx, field.String())
		if err != nil {
			return err
		}
		if exists {
			return field.Fail("The :attribute has already been taken.")
		}
		return nil
	})))
}

func Store(r *web.Request) *web.Response {
	if denied := onlySuper(r); denied != nil {
		return denied
	}
	f, err := r.Validate[CreateInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Roles.Create(r, f.Name, f.Slug); errors.Is(err, services.ErrInvalid) {
		return web.Abort(422)
	} else if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("roles.index")
}

type UpdateInput struct {
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

func (f *UpdateInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

func Update(r *web.Request) *web.Response {
	if denied := onlySuper(r); denied != nil {
		return denied
	}
	id, err := r.PathInt("role")
	if err != nil {
		return web.Abort(404)
	}
	role, err := services.From(r).Roles.Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	if err := services.From(r).Roles.CanUpdate(role); err != nil {
		return web.Abort(403)
	}
	f, err := r.Validate[UpdateInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Roles.Update(r, role, f.Name, f.IsActive); errors.Is(err, services.ErrForbidden) {
		return web.Abort(403)
	} else if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("roles.index")
}
