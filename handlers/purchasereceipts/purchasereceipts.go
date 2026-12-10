package purchasereceipts

import (
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[services.ProcurementInput]()
	if err != nil {
		return web.Abort(400)
	}
	notice, err := services.From(r).Transactions.Procurement(r, models.CurrentUser(r), input, true)
	if err != nil {
		return respond.Error(r, err)
	}
	return respond.Transaction(r, notice)
}
