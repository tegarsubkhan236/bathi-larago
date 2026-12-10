package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/access"
	"app/handlers/dashboard"
	"app/handlers/loginotps"
	"app/handlers/master"
	"app/handlers/passwordsessions"
	"app/handlers/recipes"
	"app/handlers/rolepermissions"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/handlers/transactions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response { return web.RedirectRoute("login") })
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login/otp", loginotps.Store)
		route.Post("/login", sessions.Store)
		route.Post("/login/password", passwordsessions.Store)
	})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/transactions", transactions.Index).Name("transactions.index")
		route.Post("/transactions/cash", transactions.StoreCash)
		route.Post("/transactions/refunds", transactions.StoreReturn)
		route.Post("/transactions/supplier-returns", transactions.StoreSupplierReturn)
		route.Post("/transactions/return-actions", transactions.UpdateReturn)
		route.Post("/transactions/checkout", transactions.StoreCheckout)
		route.Post("/transactions/purchases", transactions.StorePurchase)
		route.Post("/transactions/receipts", transactions.StoreReceipt)
		route.Post("/transactions/transfers", transactions.StoreTransfer)
		route.Post("/transactions/transfer-receipts", transactions.StoreTransferReceipt)
		route.Post("/transactions/stock-counts", transactions.StoreStockCount)
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Post("/businesses", access.StoreBusiness)
		route.Post("/admins", access.StoreAdmin)
		route.Post("/admin-businesses", access.StoreAdminBusiness)
		route.Post("/admin-outlets", access.StoreAdminOutlet)
		route.Post("/outlets", access.StoreOutlet)
		route.Post("/staff", access.StoreStaff)
		route.Get("/roles", roles.Index).Name("roles.index")
		route.Get("/master/{table}", master.Index).Name("master.index")
		route.Get("/master/{table}/create", master.Create)
		route.Get("/master/{table}/{id}", master.Show)
		route.Get("/master/{table}/{id}/edit", master.Edit)
		route.Post("/master/{table}", master.Store)
		route.Put("/master/{table}/{id}", master.Update)
		route.Put("/master/ms_items/{id}/recipe", recipes.Update)
		route.Delete("/master/{table}/{id}", master.Destroy)
		route.Post("/roles", roles.Store)
		route.Put("/roles/{role}", roles.Update)
		route.Post("/roles/{role}/permissions", rolepermissions.Update)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
