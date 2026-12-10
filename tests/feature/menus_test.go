package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func menuPayload(business, outlet, stock int64) map[string]any {
	return map[string]any{
		"business_id": business, "outlet_id": outlet, "name": "Es Kopi Susu", "new_category": "Minuman",
		"variants": []map[string]any{
			{
				"name":        "Regular",
				"prices":      []map[string]any{{"channel": "DINE_IN", "amount": "18000"}, {"channel": "TAKEAWAY", "amount": "18000"}},
				"ingredients": []map[string]any{{"stockItemId": stock, "quantity": "15"}},
			},
			{"name": "Large", "prices": []map[string]any{{"channel": "DINE_IN", "amount": "24000"}}},
		},
	}
}

func TestOneFormCreatesMenuWithVariantsPricesAndRecipe(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	business, outlets := outletFixture(t, client, "Menus", 1)
	outlet := outlets[0]
	if err := db.Table("ms_stock_items").Insert(ctx, db.Values{"outlet_id": outlet.ID, "division_id": business.ID, "code": "MILK", "name": "Susu", "base_unit_code": "ML"}); err != nil {
		t.Fatal(err)
	}
	stock, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_items WHERE code='MILK' AND outlet_id=?", outlet.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/menus/create?business_id=%d&outlet_id=%d", business.ID, outlet.ID)).
		AssertInertia("Menus/Create").AssertProp("stockItems.0.name", "Susu")

	client.ActingAs(&super).PostJSON("/menus", menuPayload(business.ID, outlet.ID, stock)).AssertInertia("Master/Index").AssertProp("mode", "show")

	item, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE code='ES-KOPI-SUSU' AND kind='MENU' AND outlet_id=?", outlet.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("ms_categories", db.Values{"code": "MINUMAN", "outlet_id": outlet.ID})
	for _, code := range []string{"REGULAR", "LARGE"} {
		client.AssertDatabaseHas("ms_item_variants", db.Values{"item_id": item, "code": code})
	}
	prices, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM ms_variant_prices p JOIN ms_item_variants v ON v.id=p.variant_id WHERE v.item_id=?", item)
	if err != nil || prices != 3 {
		t.Fatalf("prices = %d, err = %v", prices, err)
	}
	components, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM ms_variant_components c JOIN ms_item_variants v ON v.id=c.variant_id WHERE v.item_id=? AND v.track_stock=1", item)
	if err != nil || components != 1 {
		t.Fatalf("components = %d, err = %v", components, err)
	}

	client.ActingAs(&super).PostJSON("/menus", menuPayload(business.ID, outlet.ID, stock)).AssertInertia("Master/Index")
	client.AssertDatabaseHas("ms_items", db.Values{"code": "ES-KOPI-SUSU-2", "outlet_id": outlet.ID})
}

func TestMenuIsSavedAtomicallyAndStaysInsideItsOutlet(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	business, outlets := outletFixture(t, client, "MenuScope", 2)
	if err := db.Table("ms_stock_items").Insert(ctx, db.Values{"outlet_id": outlets[1].ID, "division_id": business.ID, "code": "OTHER", "name": "Lain", "base_unit_code": "PCS"}); err != nil {
		t.Fatal(err)
	}
	foreign, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_items WHERE code='OTHER'")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).PostJSON("/menus", menuPayload(business.ID, outlets[0].ID, foreign)).AssertStatus(422)
	client.AssertDatabaseMissing("ms_items", db.Values{"name": "Es Kopi Susu"})
	client.AssertDatabaseMissing("ms_categories", db.Values{"name": "Minuman"})

	mixed := menuPayload(business.ID, outlets[0].ID, foreign)
	mixed["variants"] = []map[string]any{{"name": "A", "prices": []map[string]any{{"channel": "BOGUS", "amount": "1000"}}}}
	client.ActingAs(&super).PostJSON("/menus", mixed).AssertStatus(422)
}

func TestMenuFormIsOnlyForFoodAndBeverage(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	business := models.Business{Name: "Toko", Kind: models.Retail, IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/menus/create?business_id=%d", business.ID)).AssertNotFound()
}

func TestMenuCreatesNewIngredientsInTheSameSave(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	business, outlets := outletFixture(t, client, "MenuIngredients", 1)
	outlet := outlets[0]
	payload := map[string]any{
		"business_id": business.ID, "outlet_id": outlet.ID, "name": "Latte",
		"new_stock_items": []map[string]any{{"ref": -1, "name": "Susu UHT", "unit": "ml"}},
		"variants": []map[string]any{
			{"name": "Regular", "ingredients": []map[string]any{{"stockItemId": -1, "quantity": "120"}}},
			{"name": "Large", "ingredients": []map[string]any{{"stockItemId": -1, "quantity": "180"}}},
		},
	}
	client.ActingAs(&super).PostJSON("/menus", payload).AssertInertia("Master/Index").AssertProp("mode", "show")
	client.AssertDatabaseHas("ms_stock_items", db.Values{"code": "SUSU-UHT", "base_unit_code": "ML", "outlet_id": outlet.ID})
	components, err := db.SelectOne[int64](client.Context(), "SELECT COUNT(*) FROM ms_variant_components c JOIN ms_stock_items s ON s.id=c.stock_item_id WHERE s.code='SUSU-UHT'")
	if err != nil || components != 2 {
		t.Fatalf("components = %d, err = %v", components, err)
	}

	payload["name"] = "Mocha"
	payload["new_stock_items"] = []map[string]any{}
	client.ActingAs(&super).PostJSON("/menus", payload).AssertStatus(422)
	client.AssertDatabaseMissing("ms_items", db.Values{"name": "Mocha"})
}
