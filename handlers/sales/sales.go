package sales

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	query, err := r.Query[services.SaleQuery]()
	if err != nil {
		return web.Abort(400)
	}
	page, err := services.From(r).Transactions.Sales(r, models.CurrentUser(r), query)
	if err != nil {
		return respond.Error(r, err)
	}
	return inertia.Render("Transactions/Sales/Index", inertia.Props(page))
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("sale")
	if err != nil {
		return web.Abort(404)
	}
	query, err := r.Query[services.SaleQuery]()
	if err != nil {
		return web.Abort(400)
	}
	page, err := services.From(r).Transactions.Sale(r, models.CurrentUser(r), query, id)
	if err != nil {
		return respond.Error(r, err)
	}
	return inertia.Render("Transactions/Sales/Show", inertia.Props(page))
}
