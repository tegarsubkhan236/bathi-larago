package menus

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

type formQuery struct {
	BusinessID int64 `json:"business_id"`
	OutletID   int64 `json:"outlet_id"`
}

func Create(r *web.Request) *web.Response {
	query, err := r.Query[formQuery]()
	if err != nil {
		return respond.Error(r, services.ErrBadInput)
	}
	props, err := services.From(r).Master.MenuForm(r, models.CurrentUser(r), query.BusinessID, query.OutletID)
	if err != nil {
		return respond.Error(r, err)
	}
	return inertia.Render("Menus/Create", inertia.Props(props))
}

type Input struct {
	BusinessID  int64                         `json:"business_id"`
	OutletID    int64                         `json:"outlet_id"`
	Name        string                        `json:"name"`
	Code        string                        `json:"code"`
	BrandName   string                        `json:"brand_name"`
	CategoryID  int64                         `json:"category_id"`
	NewCategory string                        `json:"new_category"`
	StockItems  []services.MenuStockItemInput `json:"new_stock_items"`
	Variants    []services.MenuVariantInput   `json:"variants"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BusinessID, rule.Required),
		rule.Field(&f.OutletID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(180)),
		rule.Field(&f.Variants, rule.Required, rule.Max(20)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	target, err := services.From(r).Master.CreateMenu(r, models.CurrentUser(r), services.MenuInput(form))
	if err != nil {
		return respond.Error(r, err)
	}
	inertia.Flash(r, "menuSuccess", "Menu berhasil dibuat.")
	return web.Redirect(fmt.Sprintf("/master/ms_items/%d?business_id=%d&kind=%s&outlet_id=%d", target.ID, target.BusinessID, target.Kind, target.OutletID))
}
