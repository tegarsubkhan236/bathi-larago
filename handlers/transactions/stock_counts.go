package transactions

import (
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func StoreStockCount(r *web.Request) *web.Response {
	input, err := r.Bind[services.StockCountInput]()
	if err != nil {
		return web.Abort(400)
	}
	result, err := services.From(r).Transactions.StockCount(r, models.CurrentUser(r), input)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(r, result)
}
