package returns

import (
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("return")
	if err != nil {
		return web.Abort(404)
	}
	input, err := r.Bind[services.ReturnActionInput]()
	if err != nil {
		return web.Abort(400)
	}
	input.ReturnID = id
	notice, err := services.From(r).Transactions.UpdateReturn(r, models.CurrentUser(r), input)
	if err != nil {
		return respond.Error(r, err)
	}
	return respond.Transaction(r, notice)
}
