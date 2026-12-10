package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestMenuFormSavesModifiersThatUseStock(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	business, outlets := outletFixture(t, client, "MenuModifiers", 1)
	outlet := outlets[0]
	payload := map[string]any{
		"business_id": business.ID, "outlet_id": outlet.ID, "name": "Americano",
		"new_stock_items": []map[string]any{{"ref": -1, "name": "Biji Kopi", "unit": "gr"}},
		"variants": []map[string]any{{
			"name":        "Regular",
			"ingredients": []map[string]any{{"stockItemId": -1, "quantity": "18"}},
			"modifiers": []map[string]any{{
				"name": "Tambahan", "min": 0, "max": 2,
				"options": []map[string]any{
					{"name": "Extra shot", "price": "5000", "stockItemId": -1, "quantity": "18"},
					{"name": "Less ice", "price": ""},
				},
			}},
		}},
	}
	client.ActingAs(&super).PostJSON("/menus", payload).AssertInertia("Master/Index").
		AssertProp("modifiers.0.name", "Tambahan").
		AssertProp("modifiers.0.options.0.stockName", "Biji Kopi").
		AssertProp("modifiers.0.options.0.quantity", "18").
		AssertProp("modifiers.0.options.1.price", "0.00")
	stock, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_items WHERE code='BIJI-KOPI' AND outlet_id=?", outlet.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("ms_modifier_options", db.Values{"name": "Extra shot", "stock_item_id": stock, "qty_per_sale": "18.000000"})
	client.AssertDatabaseHas("ms_modifier_options", db.Values{"name": "Less ice", "stock_item_id": nil})

	payload["name"] = "Americano Panas"
	payload["variants"].([]map[string]any)[0]["modifiers"] = []map[string]any{{
		"name": "Tambahan", "max": 1, "options": []map[string]any{{"name": "Extra shot", "stockItemId": -1, "quantity": "0"}},
	}}
	client.ActingAs(&super).PostJSON("/menus", payload).AssertStatus(422)
	client.AssertDatabaseMissing("ms_items", db.Values{"name": "Americano Panas"})
}

func TestProductPageManagesModifierGroups(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	business, outlets := outletFixture(t, client, "ProductModifiers", 2)
	outlet := outlets[0]
	for i, o := range outlets {
		if err := db.Table("ms_stock_items").Insert(ctx, db.Values{"outlet_id": o.ID, "division_id": business.ID, "code": "BEANS", "name": "Biji Kopi " + strconv.Itoa(i), "base_unit_code": "GR"}); err != nil {
			t.Fatal(err)
		}
	}
	stock, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_items WHERE code='BEANS' AND outlet_id=?", outlet.ID)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_items WHERE code='BEANS' AND outlet_id=?", outlets[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).PostJSON("/menus", map[string]any{
		"business_id": business.ID, "outlet_id": outlet.ID, "name": "Latte", "variants": []map[string]any{{"name": ""}},
	}).AssertInertia("Master/Index")
	item, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE name='Latte'")
	if err != nil {
		t.Fatal(err)
	}
	variant, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_item_variants WHERE item_id=?", item)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/master/ms_items/%d/modifiers", item)
	save := func(groups []map[string]any) map[string]any {
		return map[string]any{"business_id": business.ID, "outlet_id": outlet.ID, "variant_id": variant, "groups": groups}
	}
	client.ActingAs(&super).PutJSON(path, save([]map[string]any{{
		"name": "Tambahan", "min": 0, "max": 2, "options": []map[string]any{
			{"name": "Extra shot", "price": "5000", "stockItemId": stock, "quantity": "18"},
			{"name": "Gula aren", "price": "3000"},
		},
	}})).AssertInertia("Master/Index").AssertProp("modifiers.0.options.0.stockName", "Biji Kopi 0")
	group, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_modifier_groups WHERE variant_id=?", variant)
	if err != nil {
		t.Fatal(err)
	}
	shot, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_modifier_options WHERE name='Extra shot'")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&super).PutJSON(path, save([]map[string]any{{
		"id": group, "name": "Topping", "min": 1, "max": 1, "options": []map[string]any{
			{"id": shot, "name": "Double shot", "price": "8000", "stockItemId": stock, "quantity": "36"},
			{"name": "Oat milk", "price": "6000"},
		},
	}})).AssertInertia("Master/Index").AssertProp("modifiers.0.name", "Topping")
	client.AssertDatabaseHas("ms_modifier_options", db.Values{"id": shot, "name": "Double shot", "qty_per_sale": "36.000000"})
	client.AssertDatabaseHas("ms_modifier_options", db.Values{"group_id": group, "name": "Oat milk"})
	client.AssertDatabaseMissing("ms_modifier_options", db.Values{"name": "Gula aren"})

	client.ActingAs(&super).PutJSON(path, save([]map[string]any{{
		"id": group, "name": "Topping", "max": 1, "options": []map[string]any{{"id": shot, "name": "Double shot", "stockItemId": foreign, "quantity": "36"}},
	}})).AssertInertia("Master/Index")
	client.AssertDatabaseHas("ms_modifier_options", db.Values{"id": shot, "stock_item_id": stock})

	client.ActingAs(&super).PutJSON(path, save([]map[string]any{})).AssertInertia("Master/Index")
	client.AssertDatabaseMissing("ms_modifier_groups", db.Values{"variant_id": variant})

	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_modifier_groups?business_id=%d&outlet_id=%d", business.ID, outlet.ID)).AssertNotFound()
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_items?business_id=%d&outlet_id=%d", business.ID, outlet.ID)).
		AssertInertia("Master/Index").AssertPropMissing("available.6")
}

func TestModifierStockIsDeductedWithTheRecipe(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	type fixture struct {
		DivisionID, RegisterID, LocationID, VariantID, BeansID, OptionID int64
	}
	row, err := db.SelectOne[fixture](ctx, `SELECT r.division_id,r.id AS register_id,x.id AS location_id,v.id AS variant_id,s.id AS beans_id,o.id AS option_id
 FROM ms_cash_registers r JOIN ms_stock_locations x ON x.outlet_id=r.outlet_id AND x.kind='KITCHEN'
 JOIN ms_item_variants v ON v.sku='DEMO-KOPI-CUP' JOIN ms_stock_items s ON s.code='DEMO-BEANS'
 JOIN ms_modifier_options o ON o.name='Extra Shot' WHERE r.code='FNB-01'`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "UPDATE ms_modifier_options SET stock_item_id=?,qty_per_sale='0.018' WHERE id=?", row.BeansID, row.OptionID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "UPDATE ms_variant_prices SET valid_from='2020-01-01' WHERE variant_id=?", row.VariantID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/transactions/cash-movements", url.Values{
		"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "action": {"open"}, "amount": {"0"},
	}).AssertInertia("Transactions/Operations")
	shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", row.RegisterID)
	if err != nil {
		t.Fatal(err)
	}
	checkout := func(code string) {
		client.ActingAs(&super).Post("/transactions/checkouts", url.Values{
			"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "shift_id": idValue(shift),
			"location_id": idValue(row.LocationID), "code": {code}, "channel": {"DINE_IN"}, "method": {"CASH"}, "tendered": {"100000"},
			"items": {fmt.Sprintf(`[{"variant":%d,"quantity":"2","optionIds":[%d]}]`, row.VariantID, row.OptionID)},
		})
	}
	checkout("MODIFIER-STOCK")
	beans, err := db.SelectOne[string](ctx, `SELECT CAST(m.quantity_delta AS CHAR) FROM tr_stock_movements m JOIN tr_sales_order_lines l ON l.id=m.source_line_id
 JOIN tr_sales_orders o ON o.id=l.order_id WHERE o.order_code='MODIFIER-STOCK' AND m.source_type='SALE' AND m.stock_item_id=?`, row.BeansID)
	if err != nil || beans != "-0.076000" {
		t.Fatalf("beans for 2 cups with extra shot = %q, want -0.076000 (recipe 0.02 + shot 0.018, twice): %v", beans, err)
	}

	available, err := db.SelectOne[string](ctx, "SELECT CAST(SUM(quantity_delta) AS CHAR) FROM tr_stock_movements WHERE location_id=? AND stock_item_id=?", row.LocationID, row.BeansID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "UPDATE ms_modifier_options SET qty_per_sale=CAST(? AS DECIMAL(18,6))/2 WHERE id=?", available, row.OptionID); err != nil {
		t.Fatal(err)
	}
	checkout("MODIFIER-SHORT")
	client.AssertDatabaseMissing("tr_sales_orders", db.Values{"order_code": "MODIFIER-SHORT"})
}
