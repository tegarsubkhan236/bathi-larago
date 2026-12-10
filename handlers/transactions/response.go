package transactions

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func redirect(r *web.Request, notice services.TransactionNotice) *web.Response {
	if notice.Message != "" {
		inertia.Flash(r, notice.Key, notice.Message)
	}
	target := fmt.Sprintf("/transactions?business_id=%d", notice.BusinessID)
	if notice.Module != "" {
		target += "&module=" + notice.Module
	}
	return web.Redirect(target)
}
