package dashboard

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	query, _ := r.Query[struct {
		BusinessID int64  `json:"business_id"`
		Section    string `json:"section"`
	}]()
	if query.Section == "team" {
		return web.Redirect(fmt.Sprintf("/users?business_id=%d", query.BusinessID))
	}
	props, err := services.From(r).Dashboard.View(r, models.CurrentUser(r), query.BusinessID)
	switch {
	case errors.Is(err, services.ErrForbidden):
		return web.Abort(403)
	case errors.Is(err, services.ErrNotFound):
		return web.Abort(404)
	case err != nil:
		return web.Fail(err)
	}
	props["initialSection"] = query.Section
	return inertia.Render("Dashboard", inertia.Props(props))
}
