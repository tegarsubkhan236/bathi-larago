package transactions

import (
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func storeProcurement(r *web.Request, receiving bool) *web.Response {
	input, err := r.Bind[services.ProcurementInput]()
	if err != nil {
		return web.Abort(400)
	}
	result, err := services.From(r).Transactions.Procurement(r, models.CurrentUser(r), input, receiving)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(r, result)
}
func StorePurchase(r *web.Request) *web.Response { return storeProcurement(r, false) }

func StoreReceipt(r *web.Request) *web.Response { return storeProcurement(r, true) }
