package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adminbusinesses"
	"app/handlers/adminoutlets"
	"app/handlers/admins"
	"app/handlers/businesses"
	"app/handlers/cashmovements"
	"app/handlers/checkouts"
	"app/handlers/dashboard"
	"app/handlers/loginotps"
	"app/handlers/master"
	"app/handlers/menus"
	"app/handlers/modifiers"
	"app/handlers/outlets"
	"app/handlers/passwordsessions"
	"app/handlers/purchasereceipts"
	"app/handlers/purchases"
	"app/handlers/recipes"
	"app/handlers/refunds"
	"app/handlers/returns"
	"app/handlers/roles"
	"app/handlers/sales"
	"app/handlers/sessions"
	"app/handlers/staff"
	"app/handlers/stockcounts"
	"app/handlers/supplierreturns"
	"app/handlers/transactions"
	"app/handlers/transferreceipts"
	"app/handlers/transfers"
	"app/handlers/users"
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
		route.Get("/transactions/sales", sales.Index).Name("transactions.sales.index")
		route.Get("/transactions/sales/{sale}", sales.Show)
		route.Post("/transactions/cash-movements", cashmovements.Store)
		route.Post("/transactions/checkouts", checkouts.Store)
		route.Post("/transactions/refunds", refunds.Store)
		route.Post("/transactions/supplier-returns", supplierreturns.Store)
		route.Put("/transactions/returns/{return}", returns.Update)
		route.Post("/transactions/purchases", purchases.Store)
		route.Post("/transactions/purchase-receipts", purchasereceipts.Store)
		route.Post("/transactions/transfers", transfers.Store)
		route.Post("/transactions/transfer-receipts", transferreceipts.Store)
		route.Post("/transactions/stock-counts", stockcounts.Store)
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Post("/businesses", businesses.Store)
		route.Post("/admins", admins.Store)
		route.Post("/admin-businesses", adminbusinesses.Store)
		route.Post("/admin-outlets", adminoutlets.Store)
		route.Post("/outlets", outlets.Store)
		route.Post("/staff", staff.Store)
		route.Get("/users", users.Index).Name("users.index")
		route.Put("/users/{user}", users.Update)
		route.Get("/roles", roles.Index).Name("roles.index")
		route.Get("/roles/create", roles.Create)
		route.Get("/roles/{role}/edit", roles.Edit)
		route.Get("/menus/create", menus.Create)
		route.Post("/menus", menus.Store)
		route.Get("/master/{table}", master.Index).Name("master.index")
		route.Get("/master/{table}/create", master.Create)
		route.Get("/master/{table}/{id}", master.Show)
		route.Get("/master/{table}/{id}/edit", master.Edit)
		route.Post("/master/{table}", master.Store)
		route.Put("/master/{table}/{id}", master.Update)
		route.Put("/master/ms_items/{id}/recipe", recipes.Update)
		route.Put("/master/ms_items/{id}/modifiers", modifiers.Update)
		route.Delete("/master/{table}/{id}", master.Destroy)
		route.Post("/roles", roles.Store)
		route.Put("/roles/{role}", roles.Update)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
