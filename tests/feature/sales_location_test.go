package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestCheckoutSellsFromTheOutletDefaultLocationOnly(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	row, err := db.SelectOne[struct{ DivisionID, OutletID, RegisterID, KitchenID, StoreID, VariantID int64 }](ctx, `SELECT r.division_id,r.outlet_id,r.id AS register_id,
 k.id AS kitchen_id,g.id AS store_id,v.id AS variant_id FROM ms_cash_registers r
 JOIN ms_stock_locations k ON k.outlet_id=r.outlet_id AND k.kind='KITCHEN'
 JOIN ms_stock_locations g ON g.outlet_id=r.outlet_id AND g.kind='STORAGE'
 JOIN ms_item_variants v ON v.sku='DEMO-KOPI-CUP' WHERE r.code='FNB-01'`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "UPDATE ms_variant_prices SET valid_from='2020-01-01' WHERE variant_id=?", row.VariantID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d", row.DivisionID)).AssertInertia("Transactions/Index").
		AssertProp("checkoutRegisters.0.salesLocation", "Dapur").
		AssertProp("checkoutRegisters.0.mine", false)
	client.ActingAs(&super).Post("/transactions/cash-movements", url.Values{
		"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "action": {"open"}, "amount": {"0"},
	}).AssertInertia("Transactions/Operations")
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d", row.DivisionID)).AssertProp("checkoutRegisters.0.mine", true)
	shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", row.RegisterID)
	if err != nil {
		t.Fatal(err)
	}
	sell := func(code string) *webtest.Response {
		return client.ActingAs(&super).Post("/transactions/checkouts", url.Values{
			"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "shift_id": idValue(shift),
			"location_id": idValue(row.StoreID), "code": {code}, "channel": {"DINE_IN"}, "method": {"CASH"}, "tendered": {"100000"},
			"items": {fmt.Sprintf(`[{"variant":%d,"quantity":"1"}]`, row.VariantID)},
		}).AssertInertia("Transactions/Index")
	}

	sell("DEFAULT-LOCATION")
	client.AssertDatabaseHas("tr_sales_orders", db.Values{"order_code": "DEFAULT-LOCATION"})
	moved, err := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM tr_stock_movements m JOIN tr_sales_order_lines l ON l.id=m.source_line_id
 JOIN tr_sales_orders o ON o.id=l.order_id WHERE o.order_code='DEFAULT-LOCATION' AND m.source_type='SALE' AND m.location_id<>?`, row.KitchenID)
	if err != nil || moved != 0 {
		t.Fatalf("sale took stock outside the default location: %d, %v", moved, err)
	}

	if _, err = db.Exec(ctx, "UPDATE ms_stock_locations SET is_sales_default=(id=?) WHERE outlet_id=? ORDER BY is_sales_default DESC", row.StoreID, row.OutletID); err != nil {
		t.Fatal(err)
	}
	sell("EMPTY-STORE").AssertFlash("checkoutError", "Penjualan ditolak: stok Susu Segar di Gudang F&B tidak cukup. Tambah stok ke lokasi itu dulu.")
	client.AssertDatabaseMissing("tr_sales_orders", db.Values{"order_code": "EMPTY-STORE"})

	if _, err = db.Exec(ctx, "UPDATE ms_stock_locations SET is_sales_default=FALSE WHERE outlet_id=?", row.OutletID); err != nil {
		t.Fatal(err)
	}
	sell("NO-DEFAULT").AssertFlash("checkoutError", "Outlet ini belum punya lokasi stok default penjualan. Atur di Data master > Lokasi stok.")
	client.AssertDatabaseMissing("tr_sales_orders", db.Values{"order_code": "NO-DEFAULT"})
}

func TestStockLocationsKeepOneSalesDefaultPerOutlet(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	business, outlets := outletFixture(t, client, "Default lokasi", 2)
	save := func(outlet int64, code, kind, isDefault string) {
		client.ActingAs(&super).Post("/master/ms_stock_locations", url.Values{
			"business_id": idValue(business.ID), "outlet_id": idValue(outlet), "values[code]": {code}, "values[name]": {code},
			"values[kind]": {kind}, "values[is_sales_default]": {isDefault},
		})
	}
	save(outlets[0].ID, "FLOOR", "RETAIL", "1")
	save(outlets[1].ID, "OTHER", "RETAIL", "1")
	save(outlets[0].ID, "KITCHEN", "KITCHEN", "1")
	client.AssertDatabaseHas("ms_stock_locations", db.Values{"code": "KITCHEN", "is_sales_default": true})
	client.AssertDatabaseHas("ms_stock_locations", db.Values{"code": "FLOOR", "is_sales_default": false})
	client.AssertDatabaseHas("ms_stock_locations", db.Values{"code": "OTHER", "is_sales_default": true})

	save(outlets[0].ID, "HOLD", "QUARANTINE", "1")
	client.AssertDatabaseMissing("ms_stock_locations", db.Values{"code": "HOLD"})
	client.AssertDatabaseHas("ms_stock_locations", db.Values{"code": "KITCHEN", "is_sales_default": true})

	kitchen, err := db.SelectOne[int64](client.Context(), "SELECT id FROM ms_stock_locations WHERE code='KITCHEN'")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Delete(fmt.Sprintf("/master/ms_stock_locations/%d?business_id=%d&outlet_id=%d", kitchen, business.ID, outlets[0].ID))
	client.AssertDatabaseHas("ms_stock_locations", db.Values{"code": "KITCHEN", "active": false, "is_sales_default": false})
}
