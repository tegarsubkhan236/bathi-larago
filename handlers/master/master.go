package master

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	query, err := masterQuery(r)
	if err != nil {
		return respond.Error(r, err)
	}
	props, err := services.From(r).Master.Index(r, models.CurrentUser(r), r.PathValue("table"), query)
	if err != nil {
		return respond.Error(r, err)
	}
	return inertia.Render("Master/Index", inertia.Props(props))
}

func Create(r *web.Request) *web.Response { return detail(r, "create") }
func Show(r *web.Request) *web.Response   { return detail(r, "show") }
func Edit(r *web.Request) *web.Response   { return detail(r, "edit") }

func detail(r *web.Request, mode string) *web.Response {
	var id int64
	if mode != "create" {
		var err error
		id, err = r.PathInt("id")
		if err != nil {
			return web.Fail(err)
		}
	}
	query, err := masterQuery(r)
	if err != nil {
		return respond.Error(r, err)
	}
	props, err := services.From(r).Master.Detail(r, models.CurrentUser(r), r.PathValue("table"), id, mode, query)
	if err != nil {
		return respond.Error(r, err)
	}
	return inertia.Render("Master/Index", inertia.Props(props))
}

func Store(r *web.Request) *web.Response  { return save(r, false) }
func Update(r *web.Request) *web.Response { return save(r, true) }

func save(r *web.Request, updating bool) *web.Response {
	input, err := r.Bind[services.MasterInput]()
	if err != nil {
		return web.Fail(err)
	}
	target, err := services.From(r).Master.Save(r, models.CurrentUser(r), r.PathValue("table"), r.PathValue("id"), input, updating)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(target)
}

func Destroy(r *web.Request) *web.Response {
	query, err := masterQuery(r)
	if err != nil {
		return respond.Error(r, err)
	}
	target, err := services.From(r).Master.Destroy(r, models.CurrentUser(r), r.PathValue("table"), r.PathValue("id"), query)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(target)
}

func redirect(target *services.MasterTarget) *web.Response {
	path := "/master/" + target.Table
	if target.ID != 0 {
		path += fmt.Sprintf("/%d", target.ID)
	}
	path = fmt.Sprintf("%s?business_id=%d&kind=%s", path, target.BusinessID, target.Kind)
	if target.OutletID != 0 {
		path += fmt.Sprintf("&outlet_id=%d", target.OutletID)
	}
	return web.Redirect(path)
}

func masterQuery(r *web.Request) (services.MasterQuery, error) {
	query, err := r.Query[services.MasterQuery]()
	values := r.URL.Query()["outlet_id"]
	if err != nil || (len(values) != 0 && (len(values) != 1 || query.OutletID <= 0)) {
		return query, services.ErrBadInput
	}
	return query, nil
}
