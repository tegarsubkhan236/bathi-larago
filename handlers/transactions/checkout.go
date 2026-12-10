package transactions

import (
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func StoreCheckout(r *web.Request) *web.Response {
	input, err := r.Bind[services.CheckoutInput]()
	if err != nil {
		return web.Abort(400)
	}
	result, err := services.From(r).Transactions.Checkout(r, models.CurrentUser(r), input)
	if err != nil {
		return respond.Error(r, err)
	}
	return redirect(r, result)
}
