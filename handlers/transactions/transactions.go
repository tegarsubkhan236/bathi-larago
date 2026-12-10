package transactions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	input, err := r.Query[services.TransactionQuery]()
	if err != nil {
		return web.Abort(400)
	}
	result, err := services.From(r).Transactions.Index(r, models.CurrentUser(r), input)
	if err != nil {
		return respond.Error(r, err)
	}
	page := "Transactions/Index"
	if input.Module != "" {
		page = "Transactions/Operations"
	}
	return inertia.Render(page, inertia.Props(result))
}
