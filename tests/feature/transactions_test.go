package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"
)

func TestTransactionsShowScopedSalesAndPayments(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	division, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_divisions WHERE code=?", "FNB")
	if err != nil {
		t.Fatal(err)
	}
	sale, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_sales_orders WHERE order_code=?", "DEMO-FNB-001")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d", division)).AssertInertia("Transactions/Index").
		AssertProp("sales.0.code", "DEMO-FNB-001").
		AssertPropMissing("hasNext")
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions/sales?business_id=%d", division)).AssertInertia("Transactions/Sales/Index").
		AssertProp("sales.0.code", "DEMO-FNB-001").
		AssertProp("page", 1).
		AssertProp("hasNext", false)
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions/sales/%d?business_id=%d", sale, division)).AssertInertia("Transactions/Sales/Show").
		AssertProp("sale.code", "DEMO-FNB-001").
		AssertProp("sale.total", "38000.00").
		AssertProp("lines.0.extras", "Extra Shot").
		AssertProp("payments.0.method", "CASH")
	other, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_sales_orders WHERE order_code=?", "DEMO-VAPE-001")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions/sales/%d?business_id=%d", other, division)).AssertNotFound()
	for _, module := range []string{"payments", "transfer-receipts", "shifts", "cash", "refunds", "supplier-returns", "purchases", "receipts", "transfers", "adjustments", "movements", "balances"} {
		client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d&module=%s", division, module)).AssertInertia("Transactions/Operations").AssertProp("module", module)
	}
	cashier, err := model.Query[models.User]().Where("email", "=", "cashier@bathi.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cashier).Get("/transactions?module=purchases").AssertStatus(403)
	client.ActingAs(&cashier).Get("/transactions?module=payments").AssertInertia("Transactions/Operations").AssertProp("columns.3.label", "Metode").AssertProp("rows.0.cells.3", "CASH")
	retail, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_divisions WHERE code='MINIMARKET'")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE ms_variant_prices SET valid_from='2020-01-01' WHERE division_id=?", retail); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d", retail)).AssertInertia("Transactions/Index").
		AssertProp("checkoutProducts.0.barcode", "8990000000600").
		AssertProp("checkoutProducts.0.category", "Minuman Kemasan").
		AssertProp("checkoutProducts.0.channel", "WALK_IN")
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d&module=purchases", retail)).
		AssertInertia("Transactions/Operations").
		AssertProp("stockItems.0.code", "DEMO-WATER").
		AssertProp("stockItems.0.barcode", "8990000000600").
		AssertProp("stockItems.0.category", "Minuman Kemasan")
}

func TestSalesPageKeepsRecentSalesAndHistoryPaginates(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	division, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_divisions WHERE code=?", "FNB")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		if _, err := db.Exec(ctx, `INSERT INTO tr_sales_orders (outlet_id,division_id,order_code,channel_code,ordered_at,status)
 SELECT outlet_id,division_id,?,channel_code,ordered_at + INTERVAL ? MINUTE,status FROM tr_sales_orders WHERE order_code='DEMO-FNB-001'`,
			fmt.Sprintf("HISTORY-%02d", i), i+1); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d", division)).AssertInertia("Transactions/Index").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("sales", 5).Etc() }).
		AssertProp("sales.0.code", "HISTORY-29")
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions/sales?business_id=%d", division)).AssertInertia("Transactions/Sales/Index").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("sales", 25).Etc() }).
		AssertProp("hasNext", true)
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions/sales?business_id=%d&page=2", division)).AssertInertia("Transactions/Sales/Index").
		AssertProp("sales.5.code", "DEMO-FNB-001").
		AssertProp("hasNext", false)
	cashier, err := model.Query[models.User]().Where("email", "=", "cashier@bathi.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cashier).Get("/transactions/sales").AssertInertia("Transactions/Sales/Index").
		AssertProp("sales.0.code", "HISTORY-29")
}

func TestShiftListReturnsTableColumns(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	division, err := db.SelectOne[int64](client.Context(), "SELECT id FROM ms_divisions WHERE code=?", "FNB")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d&module=shifts", division)).
		AssertInertia("Transactions/Operations").
		AssertProp("columns.0.label", "Mesin kas").
		AssertProp("columns.3.kind", "status").
		AssertProp("columns.4.kind", "money").
		AssertProp("columns.7.label", "Selisih").
		AssertProp("rows.0.cells.3", "CLOSED").
		AssertProp("rows.0.cells.4", "100000.00").
		AssertProp("rows.0.cells.6", "124000.00")
}

func TestStockBalancesFilterAndGroupByOutlet(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	location, err := db.SelectOne[struct {
		ID         int64
		DivisionID int64
		OutletID   int64
	}](ctx, "SELECT id,division_id,outlet_id FROM ms_stock_locations WHERE name=?", "Gudang F&B")
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/transactions?module=balances&business_id=%d&outlet_id=%d", location.DivisionID, location.OutletID)
	client.ActingAs(&super).Get(path+"&location_id="+strconv.FormatInt(location.ID, 10)).
		AssertInertia("Transactions/Operations").
		AssertProp("rows.0.reference", "Biji Kopi").
		AssertProp("rows.0.subject", "Outlet Demo F&B / Gudang F&B").
		AssertProp("rows.0.detail", "8.000000 KG")
	client.ActingAs(&super).Get(path+"&group=outlet").
		AssertInertia("Transactions/Operations").
		AssertProp("rows.1.reference", "Biji Kopi").
		AssertProp("rows.1.subject", "Outlet Demo F&B").
		AssertProp("rows.1.detail", "9.960000 KG")
	otherID, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_locations WHERE name=?", "Rak Minimarket")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(path + "&location_id=" + strconv.FormatInt(otherID, 10)).AssertNotFound()
	movements := fmt.Sprintf("/transactions?module=movements&business_id=%d&outlet_id=%d", location.DivisionID, location.OutletID)
	client.ActingAs(&super).Get(movements+"&location_id="+strconv.FormatInt(location.ID, 10)).
		AssertInertia("Transactions/Operations").
		AssertProp("stockFilters.locationId", location.ID).
		AssertProp("rows.0.subject", "Outlet Demo F&B / Gudang F&B").
		AssertProp("rows.1.subject", "Outlet Demo F&B / Gudang F&B")
	client.ActingAs(&super).Get(movements + "&location_id=" + strconv.FormatInt(otherID, 10)).AssertNotFound()
}

func TestCashierOpensRecordsCashAndClosesShift(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	ctx := client.Context()
	cashier, err := model.Query[models.User]().Where("email", "=", "cashier@bathi.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	type register struct {
		ID         int64
		DivisionID int64
	}
	row, err := db.SelectOne[register](ctx, "SELECT id,division_id FROM ms_cash_registers WHERE code=?", "FNB-01")
	if err != nil {
		t.Fatal(err)
	}
	submit := func(action, amount string, shift int64) {
		client.ActingAs(&cashier).Post("/transactions/cash-movements", url.Values{
			"business_id": {strconv.FormatInt(row.DivisionID, 10)}, "register_id": {strconv.FormatInt(row.ID, 10)},
			"shift_id": {strconv.FormatInt(shift, 10)}, "action": {action}, "amount": {amount}, "reason": {"Tambahan modal"}},
		).AssertInertia("Transactions/Operations")
	}
	submit("open", "10000", 0)
	shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", row.ID)
	if err != nil {
		t.Fatal(err)
	}
	submit("CASH_IN", "5000", shift)
	submit("close", "15000", shift)
	submit("CASH_IN", "5000", shift)
	client.AssertDatabaseHas("tr_cashier_shifts", db.Values{"id": shift, "status": "CLOSED", "counted_cash": "15000"})
	count, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM tr_cashier_cash_movements WHERE cashier_shift_id=?", shift)
	if err != nil || count != 1 {
		t.Fatalf("expected one cash movement, got %d: %v", count, err)
	}
}

func TestStockCountPostsLedgerDifference(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	type initial struct {
		LocationID  int64
		StockItemID int64
		DivisionID  int64
	}
	row, err := db.SelectOne[initial](ctx, `SELECT m.location_id,m.stock_item_id,x.division_id FROM tr_stock_movements m
 JOIN ms_stock_items i ON i.id=m.stock_item_id JOIN ms_stock_locations x ON x.id=m.location_id
 WHERE i.code='DEMO-RICE' AND m.source_type='OPENING'`)
	if err != nil {
		t.Fatal(err)
	}
	input := url.Values{
		"business_id": {strconv.FormatInt(row.DivisionID, 10)}, "location_id": {strconv.FormatInt(row.LocationID, 10)},
		"item_id": {strconv.FormatInt(row.StockItemID, 10)}, "actual": {"7.25"},
	}
	client.ActingAs(&super).Post("/transactions/stock-counts", input).AssertInertia("Transactions/Operations")
	client.AssertDatabaseHas("v_tr_stock_on_hand", db.Values{"location_id": row.LocationID, "stock_item_id": row.StockItemID, "quantity_on_hand": "7.25"})
	client.ActingAs(&super).Post("/transactions/stock-counts", input).AssertInertia("Transactions/Operations")
	total, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM tr_stock_movements WHERE location_id=? AND stock_item_id=? AND source_type='ADJUSTMENT'", row.LocationID, row.StockItemID)
	if err != nil || total != 1 {
		t.Fatalf("expected one delta, got %d: %v", total, err)
	}
}

func TestSupplierPurchasePostsPartialAndFinalReceipts(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	type fixture struct {
		DivisionID int64
		OutletID   int64
		LocationID int64
		ItemID     int64
		SupplierID int64
	}
	row, err := db.SelectOne[fixture](ctx, `SELECT x.division_id,x.outlet_id,x.id AS location_id,i.id AS item_id,s.id AS supplier_id
 FROM ms_stock_locations x JOIN ms_divisions d ON d.id=x.division_id
 JOIN ms_stock_items i ON i.code='DEMO-RICE' JOIN ms_suppliers s ON s.code='DEMO-COFFEE'
 WHERE d.code='FNB' AND x.kind='KITCHEN' LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	id := func(value int64) []string { return []string{strconv.FormatInt(value, 10)} }
	otherItem, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_items WHERE code='DEMO-MILK'")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/transactions/purchases", url.Values{
		"business_id": id(row.DivisionID), "outlet_id": id(row.OutletID), "supplier_id": id(row.SupplierID),
		"number": {"TEST-PO"}, "items": {fmt.Sprintf(`[{"item":%d,"quantity":"4","cost":"12000"},{"item":%d,"quantity":"1","cost":"10000"}]`, row.ItemID, otherItem)},
	}).AssertInertia("Transactions/Operations")
	line, err := db.SelectOne[int64](ctx, `SELECT l.id FROM tr_purchase_order_lines l JOIN tr_purchase_orders p ON p.id=l.po_id WHERE p.po_number='TEST-PO' AND l.line_no=1`)
	if err != nil {
		t.Fatal(err)
	}
	receive := func(number, qty string) {
		client.ActingAs(&super).Post("/transactions/purchase-receipts", url.Values{
			"business_id": id(row.DivisionID), "location_id": id(row.LocationID), "line_id": id(line), "number": {number}, "quantity": {qty},
		}).AssertInertia("Transactions/Operations")
	}
	secondLine, err := db.SelectOne[int64](ctx, `SELECT l.id FROM tr_purchase_order_lines l JOIN tr_purchase_orders p ON p.id=l.po_id WHERE p.po_number='TEST-PO' AND l.line_no=2`)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/transactions/purchase-receipts", url.Values{
		"business_id": id(row.DivisionID), "location_id": id(row.LocationID),
		"items": {fmt.Sprintf(`[{"item":%d,"quantity":"1.5"},{"item":%d,"quantity":"1"}]`, line, secondLine)},
	}).AssertInertia("Transactions/Operations")
	count, err := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM tr_goods_receipt_lines d JOIN tr_goods_receipts g ON g.id=d.receipt_id
 WHERE g.receipt_no LIKE 'GR-%' AND d.po_line_id IN (?,?)`, line, secondLine)
	if err != nil || count != 2 {
		t.Fatalf("expected two lines in generated receipt, got %d: %v", count, err)
	}
	client.AssertDatabaseHas("tr_purchase_orders", db.Values{"po_number": "TEST-PO", "status": "PARTIAL"})
	receive("TEST-GR-INVALID", "3")
	client.AssertDatabaseHas("tr_purchase_orders", db.Values{"po_number": "TEST-PO", "status": "PARTIAL"})
	receive("TEST-GR-2", "2.5")
	client.AssertDatabaseHas("tr_purchase_orders", db.Values{"po_number": "TEST-PO", "status": "RECEIVED"})
	total, err := db.SelectOne[string](ctx, `SELECT CAST(SUM(m.quantity_delta) AS CHAR) FROM tr_stock_movements m
 JOIN tr_goods_receipt_lines d ON d.id=m.source_line_id WHERE m.source_type='PO_RECEIPT' AND d.po_line_id=?`, line)
	if err != nil || total != "4.000000" {
		t.Fatalf("expected 4 units posted, got %s: %v", total, err)
	}
}

func TestStockTransferSendsThenReceivesInParts(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	type fixture struct {
		DivisionID int64
		FromID     int64
		ToID       int64
		ItemID     int64
	}
	row, err := db.SelectOne[fixture](ctx, `SELECT t.division_id,t.from_location_id AS from_id,t.to_location_id AS to_id,l.stock_item_id AS item_id
 FROM tr_stock_transfers t JOIN tr_stock_transfer_lines l ON l.transfer_id=t.id WHERE t.transfer_no='DEMO-TR-FNB-001'`)
	if err != nil {
		t.Fatal(err)
	}
	id := func(value int64) []string { return []string{strconv.FormatInt(value, 10)} }
	client.ActingAs(&super).Post("/transactions/transfers", url.Values{"business_id": id(row.DivisionID),
		"from": id(row.FromID), "to": id(row.ToID), "item_id": id(row.ItemID), "number": {"TEST-TRANSFER"}, "quantity": {"1"},
	}).AssertInertia("Transactions/Operations")
	line, err := db.SelectOne[int64](ctx, `SELECT l.id FROM tr_stock_transfer_lines l JOIN tr_stock_transfers t ON t.id=l.transfer_id WHERE t.transfer_no='TEST-TRANSFER'`)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("tr_stock_movements", db.Values{"location_id": row.FromID, "source_type": "TRANSFER_SEND", "source_line_id": line, "quantity_delta": "-1"})
	receive := func(number, qty string) {
		client.ActingAs(&super).Post("/transactions/transfer-receipts", url.Values{
			"business_id": id(row.DivisionID), "line_id": id(line), "number": {number}, "quantity": {qty},
		}).AssertInertia("Transactions/Operations")
	}
	receive("TEST-TR-1", "0.4")
	client.AssertDatabaseHas("tr_stock_transfers", db.Values{"transfer_no": "TEST-TRANSFER", "status": "PARTIAL"})
	receive("TEST-TR-INVALID", "0.7")
	receive("TEST-TR-2", "0.6")
	client.AssertDatabaseHas("tr_stock_transfers", db.Values{"transfer_no": "TEST-TRANSFER", "status": "RECEIVED"})
	amount, err := db.SelectOne[string](ctx, `SELECT CAST(SUM(m.quantity_delta) AS CHAR) FROM tr_stock_movements m
 JOIN tr_stock_transfer_receipt_lines d ON d.id=m.source_line_id
 WHERE m.source_type='TRANSFER_RECEIPT' AND d.transfer_line_id=? AND m.location_id=?`, line, row.ToID)
	if err != nil || amount != "1.000000" {
		t.Fatalf("expected exactly one unit received, got %s: %v", amount, err)
	}
}

func TestCheckoutPostsPaymentAndStockOnlyOnce(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	type fixture struct {
		DivisionID int64
		RegisterID int64
		LocationID int64
		VariantID  int64
	}
	row, err := db.SelectOne[fixture](ctx, `SELECT r.division_id,r.id AS register_id,x.id AS location_id,v.id AS variant_id
 FROM ms_cash_registers r JOIN ms_stock_locations x ON x.outlet_id=r.outlet_id AND x.kind='KITCHEN'
 JOIN ms_item_variants v ON v.sku='DEMO-KOPI-CUP' WHERE r.code='FNB-01'`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "UPDATE ms_variant_prices SET valid_from='2020-01-01' WHERE variant_id=?", row.VariantID); err != nil {
		t.Fatal(err)
	}
	id := func(value int64) []string { return []string{strconv.FormatInt(value, 10)} }
	client.ActingAs(&super).Post("/transactions/cash-movements", url.Values{
		"business_id": id(row.DivisionID), "register_id": id(row.RegisterID), "action": {"open"}, "amount": {"0"},
	}).AssertInertia("Transactions/Operations")
	shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", row.RegisterID)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"business_id": id(row.DivisionID), "register_id": id(row.RegisterID), "shift_id": id(shift),
		"location_id": id(row.LocationID), "variant_id": id(row.VariantID), "code": {"TEST-CHECKOUT"}, "channel": {"DINE_IN"}, "quantity": {"1"},
		"method": {"CASH"}, "tendered": {"22000"}}
	option, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_modifier_options WHERE name='Extra Shot'")
	if err != nil {
		t.Fatal(err)
	}
	form.Set("options", strconv.FormatInt(option, 10))
	for range 2 {
		client.ActingAs(&super).Post("/transactions/checkouts", form).AssertInertia("Transactions/Index")
	}
	order, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_sales_orders WHERE order_code='TEST-CHECKOUT'")
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("tr_payments", db.Values{"order_id": order, "cashier_shift_id": shift, "amount": "20000", "tendered_amount": "22000"})
	count, err := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM tr_stock_movements m JOIN tr_sales_order_lines l ON l.id=m.source_line_id
 WHERE m.source_type='SALE' AND l.order_id=?`, order)
	if err != nil || count != 2 {
		t.Fatalf("expected two component debits, got %d: %v", count, err)
	}
	form.Set("method", "QRIS")
	form.Set("code", "TEST-QRIS")
	form.Set("reference", "TEST-QRIS-REFERENCE")
	client.ActingAs(&super).Post("/transactions/checkouts", form).AssertInertia("Transactions/Index")
	client.AssertDatabaseHas("tr_payments", db.Values{"method_code": "QRIS", "external_reference": "TEST-QRIS-REFERENCE", "amount": "20000"})
	form.Set("code", "TEST-QRIS-DUPLICATE")
	client.ActingAs(&super).Post("/transactions/checkouts", form).AssertInertia("Transactions/Index")
	duplicate, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM tr_sales_orders WHERE order_code='TEST-QRIS-DUPLICATE'")
	if err != nil || duplicate != 0 {
		t.Fatalf("duplicate QRIS reference created an order: %d, %v", duplicate, err)
	}
	form.Del("code")
	form.Set("method", "CASH")
	form.Set("tendered", "40000")
	form.Del("reference")
	form.Del("options")
	form.Set("items", fmt.Sprintf(`[{"variant":%d,"quantity":"1","optionIds":[%d]},{"variant":%d,"quantity":"1"}]`, row.VariantID, option, row.VariantID))
	client.ActingAs(&super).Post("/transactions/checkouts", form).AssertInertia("Transactions/Index")
	generated, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_sales_orders WHERE order_code LIKE 'POS-%' AND created_shift_id=?", shift)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("tr_sales_order_lines", db.Values{"order_id": generated, "line_no": 2, "quantity": "1"})
	client.AssertDatabaseHas("tr_payments", db.Values{"order_id": generated, "amount": "38000"})
}

func TestReturnRequestsReserveOnlyEligibleQuantities(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	type source struct {
		ID         int64
		DivisionID int64
		LocationID int64
	}
	customer, err := db.SelectOne[source](ctx, `SELECT l.id,o.division_id,0 AS location_id FROM tr_sales_order_lines l
 JOIN tr_sales_orders o ON o.id=l.order_id WHERE o.order_code='DEMO-MINI-001'`)
	if err != nil {
		t.Fatal(err)
	}
	supplier, err := db.SelectOne[source](ctx, `SELECT l.id,p.division_id,g.location_id FROM tr_goods_receipt_lines l
 JOIN tr_goods_receipts g ON g.id=l.receipt_id JOIN tr_purchase_orders p ON p.id=g.po_id WHERE g.receipt_no='DEMO-GR-FNB-001'`)
	if err != nil {
		t.Fatal(err)
	}
	id := func(value int64) []string { return []string{strconv.FormatInt(value, 10)} }
	for _, example := range []struct {
		url, number, kind string
		source            source
	}{
		{"/transactions/refunds", "TEST-CUSTOMER-RETURN", "CUSTOMER", customer},
		{"/transactions/supplier-returns", "TEST-SUPPLIER-RETURN", "PURCHASE", supplier},
	} {
		client.ActingAs(&super).Post(example.url, url.Values{"business_id": id(example.source.DivisionID),
			"line_id": id(example.source.ID), "location_id": id(example.source.LocationID), "number": {example.number},
			"quantity": {"1"}, "reason": {"Barang rusak"}, "reason_code": {"DAMAGED"}}).AssertInertia("Transactions/Operations")
		client.AssertDatabaseHas("tr_refunds", db.Values{"external_reference": example.number, "refund_kind": example.kind, "status": "REQUESTED"})
		request, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_refunds WHERE external_reference=?", example.number)
		if err != nil {
			t.Fatal(err)
		}
		module := "refunds"
		if example.kind == "PURCHASE" {
			module = "supplier-returns"
		}
		form := url.Values{"business_id": id(example.source.DivisionID), "module": {module}, "action": {"approve"}}
		returnURL := fmt.Sprintf("/transactions/returns/%d", request)
		client.ActingAs(&super).Put(returnURL, form).AssertInertia("Transactions/Operations")
		client.AssertDatabaseHas("tr_refunds", db.Values{"id": request, "status": "APPROVED"})
		if example.kind == "PURCHASE" {
			form.Set("action", "ship")
			form.Set("evidence", "TEST-SURAT-JALAN")
			client.ActingAs(&super).Put(returnURL, form).AssertInertia("Transactions/Operations")
			client.AssertDatabaseHas("tr_refunds", db.Values{"id": request, "status": "SHIPPED"})
			form.Set("action", "settle")
			form.Set("settlement", "CREDIT")
			client.ActingAs(&super).Put(returnURL, form).AssertInertia("Transactions/Operations")
			client.AssertDatabaseHas("tr_refunds", db.Values{"id": request, "status": "SETTLED"})
		} else {
			register, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_cash_registers WHERE code='MINI-01'")
			if err != nil {
				t.Fatal(err)
			}
			client.ActingAs(&super).Post("/transactions/cash-movements", url.Values{"business_id": id(example.source.DivisionID), "register_id": id(register), "action": {"open"}, "amount": {"50000"}}).AssertInertia("Transactions/Operations")
			shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", register)
			if err != nil {
				t.Fatal(err)
			}
			form.Set("action", "complete")
			form.Set("restock", "1")
			form.Set("shift_id", strconv.FormatInt(shift, 10))
			client.ActingAs(&super).Put(returnURL, form).AssertInertia("Transactions/Operations")
			client.AssertDatabaseHas("tr_refunds", db.Values{"id": request, "status": "COMPLETED", "cashier_shift_id": shift})
			line, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_refund_lines WHERE refund_id=?", request)
			if err != nil {
				t.Fatal(err)
			}
			client.AssertDatabaseHas("tr_stock_movements", db.Values{"source_type": "REFUND", "source_line_id": line, "quantity_delta": "1"})
		}
	}
}

func TestPartialRefundsAllocateRoundingWithoutExceedingLineTotal(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	type sale struct{ ID, DivisionID, LineID int64 }
	row, err := db.SelectOne[sale](ctx, `SELECT o.id,o.division_id,l.id AS line_id
		FROM tr_sales_orders o JOIN tr_sales_order_lines l ON l.order_id=o.id WHERE o.order_code='DEMO-VAPE-001'`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE tr_sales_order_lines SET quantity=3,unit_price=1,discount_amount=2 WHERE id=?", row.LineID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE tr_payments SET amount=1 WHERE order_id=?", row.ID); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"0.33", "0.34", "0.33"} {
		number := fmt.Sprintf("ROUNDING-%d", i)
		client.ActingAs(&super).Post("/transactions/refunds", url.Values{
			"business_id": {strconv.FormatInt(row.DivisionID, 10)},
			"line_id":     {strconv.FormatInt(row.LineID, 10)}, "number": {number}, "quantity": {"1"}, "reason": {"Partial return"},
		}).AssertInertia("Transactions/Operations")
		actual, err := db.SelectOne[string](ctx, `SELECT CAST(l.amount AS CHAR) FROM tr_refund_lines l
            JOIN tr_refunds f ON f.id=l.refund_id WHERE f.external_reference=?`, number)
		if err != nil || actual != want {
			t.Fatalf("refund %s amount = %q, want %q: %v", number, actual, want, err)
		}
	}
}

func TestTransferBetweenOutletsRequiresSameItemCodeAndUnit(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	business, outlets := outletFixture(t, client, "Transfer", 2)
	origin, target := outlets[0], outlets[1]
	locations := map[int64]int64{}
	for _, outlet := range outlets {
		location, err := db.Table("ms_stock_locations").InsertGetID(ctx, db.Values{"outlet_id": outlet.ID, "division_id": business.ID, "code": "MAIN", "name": "Main " + outlet.Name})
		if err != nil {
			t.Fatal(err)
		}
		locations[outlet.ID] = location
	}
	stock := func(outlet models.Outlet, code, unit string) int64 {
		item, err := db.Table("ms_stock_items").InsertGetID(ctx, db.Values{"outlet_id": outlet.ID, "division_id": business.ID, "code": code, "name": code, "base_unit_code": unit})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	matching := stock(origin, "BEANS", "KG")
	stock(target, "BEANS", "KG")
	missing := stock(origin, "ONLY-HERE", "KG")
	otherUnit := stock(origin, "MILK", "LITER")
	stock(target, "MILK", "PCS")
	for i, item := range []int64{matching, missing, otherUnit} {
		if err := db.Table("tr_stock_movements").Insert(ctx, db.Values{
			"outlet_id": origin.ID, "location_id": locations[origin.ID], "stock_item_id": item,
			"occurred_at": "2026-01-01 00:00:00", "source_type": "OPENING", "source_line_id": i + 1, "quantity_delta": "10",
		}); err != nil {
			t.Fatal(err)
		}
	}
	send := func(number string, item int64) {
		client.ActingAs(&super).Post("/transactions/transfers", url.Values{
			"business_id": idValue(business.ID), "from": idValue(locations[origin.ID]), "to": idValue(locations[target.ID]),
			"item_id": idValue(item), "number": {number}, "quantity": {"2"},
		})
	}
	send("OK", matching)
	send("NO-CODE", missing)
	send("NO-UNIT", otherUnit)
	client.AssertDatabaseHas("tr_stock_transfers", db.Values{"transfer_no": "OK", "status": "SENT"})
	client.AssertDatabaseMissing("tr_stock_transfers", db.Values{"transfer_no": "NO-CODE"})
	client.AssertDatabaseMissing("tr_stock_transfers", db.Values{"transfer_no": "NO-UNIT"})
	destination, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_stock_items WHERE outlet_id=? AND code='BEANS'", target.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("tr_stock_transfer_lines", db.Values{"stock_item_id": matching, "to_stock_item_id": destination})
}

func TestCheckoutUsesTheTierPriceForTheLineQuantity(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	row, err := db.SelectOne[struct{ DivisionID, OutletID, RegisterID, LocationID, VariantID int64 }](ctx, `SELECT r.division_id,r.outlet_id,r.id AS register_id,x.id AS location_id,v.id AS variant_id
 FROM ms_cash_registers r JOIN ms_stock_locations x ON x.outlet_id=r.outlet_id AND x.kind='KITCHEN'
 JOIN ms_item_variants v ON v.sku='DEMO-KOPI-CUP' AND v.outlet_id=r.outlet_id WHERE r.code='FNB-01'`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "UPDATE ms_variant_prices SET valid_from='2020-01-01' WHERE variant_id=?", row.VariantID); err != nil {
		t.Fatal(err)
	}
	base, err := db.SelectOne[string](ctx, "SELECT CAST(amount AS CHAR) FROM ms_variant_prices WHERE variant_id=? AND channel_code='DINE_IN'", row.VariantID)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Table("ms_variant_prices").Insert(ctx, db.Values{
		"outlet_id": row.OutletID, "division_id": row.DivisionID, "variant_id": row.VariantID,
		"channel_code": "DINE_IN", "min_quantity": "3", "valid_from": "2020-01-01 00:00:00", "amount": "15000",
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d", row.DivisionID)).AssertInertia("Transactions/Index").
		AssertProp("checkoutProducts.0.amount", base).
		AssertProp("checkoutProducts.0.tiers.0.minQuantity", "3.0000").
		AssertProp("checkoutProducts.0.tiers.0.amount", "15000.00")
	client.ActingAs(&super).Post("/transactions/cash-movements", url.Values{
		"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "action": {"open"}, "amount": {"0"},
	}).AssertInertia("Transactions/Operations")
	shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", row.RegisterID)
	if err != nil {
		t.Fatal(err)
	}
	sell := func(code, quantity string) {
		client.ActingAs(&super).Post("/transactions/checkouts", url.Values{
			"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "shift_id": idValue(shift),
			"location_id": idValue(row.LocationID), "variant_id": idValue(row.VariantID), "code": {code},
			"channel": {"DINE_IN"}, "quantity": {quantity}, "method": {"CASH"}, "tendered": {"100000"},
		}).AssertInertia("Transactions/Index")
	}
	sell("TIER-TWO", "2")
	sell("TIER-THREE", "3")
	price := func(code string) string {
		value, err := db.SelectOne[string](ctx, `SELECT CAST(l.unit_price AS CHAR) FROM tr_sales_order_lines l JOIN tr_sales_orders o ON o.id=l.order_id WHERE o.order_code=?`, code)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	if got := price("TIER-TWO"); got != base {
		t.Fatalf("two cups price = %s, want base %s", got, base)
	}
	if got := price("TIER-THREE"); got != "15000.00" {
		t.Fatalf("three cups price = %s, want tier 15000.00", got)
	}
}

func TestTransactionsFollowTheHeaderOutletFilter(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	sale, err := db.SelectOne[struct{ DivisionID, OutletID int64 }](ctx, "SELECT division_id, outlet_id FROM tr_sales_orders WHERE order_code='DEMO-FNB-001'")
	if err != nil {
		t.Fatal(err)
	}
	elsewhere, err := db.SelectOne[int64](ctx, "SELECT outlet_id FROM tr_sales_orders WHERE order_code='DEMO-VAPE-001'")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions/sales?business_id=%d&outlet_id=%d", sale.DivisionID, sale.OutletID)).
		AssertInertia("Transactions/Sales/Index").
		AssertProp("sales.0.code", "DEMO-FNB-001")
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions/sales?business_id=%d&outlet_id=%d", sale.DivisionID, elsewhere)).AssertNotFound()
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d&module=payments&outlet_id=%d", sale.DivisionID, sale.OutletID)).
		AssertInertia("Transactions/Operations").
		AssertProp("rows.0.cells.3", "CASH")
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d&module=payments&outlet_id=%d", sale.DivisionID, elsewhere)).AssertNotFound()
	client.ActingAs(&super).Get(fmt.Sprintf("/transactions?business_id=%d&outlet_id=%d", sale.DivisionID, elsewhere)).AssertNotFound()
}
