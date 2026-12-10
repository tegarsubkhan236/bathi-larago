package transactions

import (
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func storeReturn(r *web.Request, supplier bool) *web.Response {
	input, err := r.Bind[services.ReturnInput]()
	if err != nil {
		return web.Abort(400)
	}
	result, err := services.From(r).Transactions.RequestReturn(r, models.CurrentUser(r), input, supplier)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(r, result)
}
func UpdateReturn(r *web.Request) *web.Response {
	input, err := r.Bind[services.ReturnActionInput]()
	if err != nil {
		return web.Abort(400)
	}
	result, err := services.From(r).Transactions.UpdateReturn(r, models.CurrentUser(r), input)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(r, result)
}
func StoreSupplierReturn(r *web.Request) *web.Response { return storeReturn(r, true) }

func StoreReturn(r *web.Request) *web.Response { return storeReturn(r, false) }
