package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestDemoPOSSeederCoversThreeDivisionsAndStockLedger(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	client.Seed("fixture-pos")
	for _, table := range []string{
		"ms_suppliers", "ms_categories", "ms_items", "ms_item_variants",
		"ms_stock_items", "ms_variant_components", "ms_modifier_groups", "ms_modifier_options",
		"ms_variant_prices", "ms_stock_locations", "ms_cash_registers",
		"tr_cashier_shifts", "tr_cashier_cash_movements", "tr_sales_orders", "tr_sales_order_lines",
		"tr_sales_line_modifiers", "tr_payments", "tr_refunds", "tr_refund_lines",
		"tr_purchase_orders", "tr_purchase_order_lines", "tr_goods_receipts", "tr_goods_receipt_lines",
		"tr_stock_transfers", "tr_stock_transfer_lines", "tr_stock_transfer_receipts",
		"tr_stock_transfer_receipt_lines", "tr_stock_adjustments", "tr_stock_adjustment_lines",
		"tr_stock_movements",
	} {
		count, err := db.SelectOne[int64](client.Context(), "SELECT COUNT(*) FROM `"+table+"`")
		if err != nil || count == 0 {
			t.Errorf("%s has %d demo rows: %v", table, count, err)
		}
	}
	orders, err := db.SelectOne[int64](client.Context(), "SELECT COUNT(*) FROM tr_sales_orders WHERE order_code LIKE 'DEMO-%'")
	if err != nil || orders != 3 {
		t.Fatalf("demo order count = %d, want 3: %v", orders, err)
	}
	for _, test := range []struct {
		location, stock string
		want            float64
	}{
		{"Rak Minimarket", "Air Mineral 600 ml", 21},
		{"Rak Vapestore", "Liquid Vape 30 ml", 9},
		{"Dapur", "Susu Segar", 4.5},
	} {
		got, err := db.SelectOne[float64](client.Context(), `SELECT v.quantity_on_hand FROM v_tr_stock_on_hand v
JOIN ms_stock_locations l ON l.id=v.location_id JOIN ms_stock_items i ON i.id=v.stock_item_id
WHERE l.name=? AND i.name=?`, test.location, test.stock)
		if err != nil || got != test.want {
			t.Errorf("stock %s/%s = %v, want %v: %v", test.location, test.stock, got, test.want, err)
		}
	}
}
