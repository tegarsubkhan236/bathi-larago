package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
	"app/tests"
)

func TestPOSSchemaAndRoleGrants(t *testing.T) {
	client := tests.New(t)
	for _, name := range []string{
		"ms_divisions", "ms_items", "ms_item_variants",
		"ms_stock_items", "ms_variant_components", "ms_variant_prices", "ms_suppliers",
		"tr_sales_orders", "tr_payments", "tr_refunds", "tr_stock_movements",
		"tr_purchase_orders", "tr_goods_receipts", "tr_stock_transfers",
		"ms_cash_registers", "tr_cashier_shifts", "tr_cashier_cash_movements",
	} {
		exists, err := schema.HasTable(client.Context(), name)
		if err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Errorf("missing POS table %s", name)
		}
	}
	for _, test := range []struct{ role, permission string }{
		{"cashier", "sale.create"},
		{"service", "dining.operate"},
		{"kitchen", "kitchen.update"},
		{"stock", "transfer.manage"},
		{"supervisor", "refund.approve"},
		{"admin", "catalog.manage"},
	} {
		count, err := db.SelectOne[int64](client.Context(), `SELECT COUNT(*) FROM cr_role_permissions rp JOIN cr_roles r ON r.id = rp.role_id JOIN cr_permissions p ON p.id = rp.permission_id WHERE r.slug = ? AND p.slug = ?`, test.role, test.permission)
		if err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("missing %s grant for %s", test.permission, test.role)
		}
	}
	for _, test := range []struct{ role, permission string }{
		{"cashier", "refund.approve"},
		{"service", "dining.manage"},
		{"kitchen", "sale.create"},
		{"stock", "stock.adjust"},
	} {
		count, err := db.SelectOne[int64](client.Context(), `SELECT COUNT(*) FROM cr_role_permissions rp JOIN cr_roles r ON r.id = rp.role_id JOIN cr_permissions p ON p.id = rp.permission_id WHERE r.slug = ? AND p.slug = ?`, test.role, test.permission)
		if err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Errorf("unexpected %s grant for %s", test.permission, test.role)
		}
	}
}

func TestOtimShiftAndTransferConstraints(t *testing.T) {
	client := tests.New(t)
	user := testUser(t, client, models.SuperAdmin, true)
	business := models.Business{Name: "POS", IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Name: "Main", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	first := business.ID
	otherBusiness := models.Business{Name: "Retail", Kind: models.Retail, IsActive: true}
	if err := model.Create(client.Context(), &otherBusiness); err != nil {
		t.Fatal(err)
	}
	otherOutlet := models.Outlet{BusinessID: otherBusiness.ID, Name: "Other", IsActive: true}
	if err := model.Create(client.Context(), &otherOutlet); err != nil {
		t.Fatal(err)
	}
	second := otherBusiness.ID
	registerID, err := db.Table("ms_cash_registers").InsertGetID(client.Context(), db.Values{"outlet_id": outlet.ID, "division_id": first, "code": "K1", "name": "Kasir 1"})
	if err != nil {
		t.Fatal(err)
	}
	shift := db.Values{"cash_register_id": registerID, "opened_by_user_id": user.ID, "opened_at": "2026-12-06 09:00:00"}
	if err := db.Table("tr_cashier_shifts").Insert(client.Context(), shift); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("tr_cashier_shifts").Insert(client.Context(), shift); err == nil {
		t.Fatal("register accepted two open shifts")
	}
	fromID, err := db.Table("ms_stock_locations").InsertGetID(client.Context(), db.Values{"outlet_id": outlet.ID, "division_id": first, "code": "A", "name": "A"})
	if err != nil {
		t.Fatal(err)
	}
	toID, err := db.Table("ms_stock_locations").InsertGetID(client.Context(), db.Values{"outlet_id": otherOutlet.ID, "division_id": second, "code": "B", "name": "B"})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Table("tr_stock_transfers").Insert(client.Context(), db.Values{"transfer_no": "T1", "division_id": first, "from_location_id": fromID, "to_location_id": toID, "requested_at": "2026-12-06 09:00:00"}); err == nil {
		t.Fatal("transfer crossed divisions")
	}
}

func TestRefundCannotReferencePaymentFromAnotherOrder(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	ctx := client.Context()
	order, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_sales_orders WHERE order_code='DEMO-MINI-001'")
	if err != nil {
		t.Fatal(err)
	}
	payment, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_payments WHERE order_id<>? ORDER BY id LIMIT 1", order)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(ctx, `INSERT INTO tr_refunds(refund_kind,order_id,payment_id,requested_at)
        VALUES('CUSTOMER',?,?,CURRENT_TIMESTAMP(6))`, order, payment)
	if err == nil || !strings.Contains(err.Error(), "fk_refund_payment_order") {
		t.Fatalf("expected database to reject unrelated payment through fk_refund_payment_order, got %v", err)
	}
}
