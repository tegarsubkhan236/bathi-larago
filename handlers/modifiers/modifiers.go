package modifiers

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/respond"
	"app/models"
	"app/services"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[services.ModifierInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Master.UpdateModifiers(r, models.CurrentUser(r), id, input)
	switch {
	case errors.Is(err, services.ErrInvalid):
		inertia.Flash(r, "modifierError", "Periksa lagi: setiap grup butuh nama dan minimal satu pilihan, nama tidak boleh kembar, dan bahan stok perlu jumlah lebih dari 0.")
	case err != nil:
		return respond.Error(r, err)
	default:
		inertia.Flash(r, "modifierSuccess", "Pilihan tambahan berhasil disimpan.")
	}
	target := fmt.Sprintf("/master/ms_items/%d?business_id=%d", id, input.BusinessID)
	if input.OutletID > 0 {
		target += fmt.Sprintf("&outlet_id=%d", input.OutletID)
	}
	return web.Redirect(target)
}
