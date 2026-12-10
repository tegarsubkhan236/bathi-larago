package transactions

import (
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func storeTransfer(r *web.Request, receiving bool) *web.Response {
	input, err := r.Bind[services.TransferInput]()
	if err != nil {
		return web.Abort(400)
	}
	result, err := services.From(r).Transactions.Transfer(r, models.CurrentUser(r), input, receiving)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(r, result)
}
func StoreTransferReceipt(r *web.Request) *web.Response { return storeTransfer(r, true) }

func StoreTransfer(r *web.Request) *web.Response { return storeTransfer(r, false) }
