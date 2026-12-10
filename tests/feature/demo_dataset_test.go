package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestDemoCatalogAndTransactions(t *testing.T) {
	client := tests.New(t)
	client.Seed("demo-accounts", "demo-pos")
	client.Seed("demo-accounts", "demo-pos")

	ctx := client.Context()
	super := testUser(t, client, models.SuperAdmin, true)
	for _, code := range []string{"FNB", "MINIMARKET", "VAPESTORE"} {
		division, err := db.SelectOne[struct {
			ID       int64
			Outlets  int
			Products int
		}](ctx, `SELECT d.id,
			(SELECT COUNT(*) FROM ms_outlets o WHERE o.business_id=d.id) AS outlets,
			(SELECT COUNT(DISTINCT i.code) FROM ms_items i WHERE i.division_id=d.id AND i.category_id IS NOT NULL) AS products
			FROM ms_divisions d WHERE d.code=?`, code)
		if err != nil || division.Outlets != 3 || division.Products != 10 {
			t.Fatalf("%s: outlets=%d, products=%d, err=%v; want 3 outlets and 10 categorized products", code, division.Outlets, division.Products, err)
		}
		client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d", division.ID)).
			AssertInertia("Transactions/Index").AssertInertiaMatches(func(props *webtest.JSON) { props.Has("sales.0.code") })
		for _, module := range []string{"payments", "shifts", "cash", "refunds", "purchases", "receipts", "supplier-returns", "balances", "movements", "transfers", "transfer-receipts", "adjustments"} {
			client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d&module=%s", division.ID, module)).
				AssertInertia("Transactions/Operations").AssertInertiaMatches(func(props *webtest.JSON) { props.Has("rows.0.reference") })
		}
	}
	for _, check := range []struct {
		query string
		want  int
	}{
		{"SELECT COUNT(*) FROM ms_items", 90},
		{"SELECT COUNT(*) FROM ms_item_variants", 90},
		{"SELECT COUNT(*) FROM ms_suppliers", 18},
		{"SELECT COUNT(*) FROM tr_sales_orders", 9},
		{"SELECT COUNT(*) FROM tr_stock_transfer_lines l JOIN ms_stock_items a ON a.id=l.stock_item_id JOIN ms_stock_items b ON b.id=l.to_stock_item_id WHERE a.code<>b.code OR a.outlet_id=b.outlet_id", 0},
		{"SELECT COUNT(*) FROM v_tr_stock_on_hand WHERE quantity_on_hand < 0", 0},
		{"SELECT COUNT(*) FROM tr_stock_transfers t JOIN ms_stock_locations a ON a.id=t.from_location_id JOIN ms_stock_locations b ON b.id=t.to_location_id WHERE a.outlet_id<>b.outlet_id", 6},
	} {
		count, err := db.SelectOne[int](ctx, check.query)
		if err != nil || count != check.want {
			t.Errorf("%s = %d, want %d: %v", check.query, count, check.want, err)
		}
	}
}
