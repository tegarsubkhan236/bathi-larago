package recipes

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
	input, err := r.Bind[services.RecipeInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Master.UpdateRecipe(r, models.CurrentUser(r), id, input)
	switch {
	case errors.Is(err, services.ErrInvalid):
		inertia.Flash(r, "recipeError", "Pilih barang stok yang berbeda dan masukkan jumlah yang valid. Produk retail hanya boleh satu barang dengan jumlah 1.")
	case err != nil:
		return respond.Error(r, err)
	default:
		inertia.Flash(r, "recipeSuccess", "Data stok produk berhasil disimpan.")
	}
	target := fmt.Sprintf("/master/ms_items/%d?business_id=%d", id, input.BusinessID)
	if input.OutletID > 0 {
		target += fmt.Sprintf("&outlet_id=%d", input.OutletID)
	}
	return web.Redirect(target)
}
