package posfixture

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

const demoDay = "2026-12-06"

type posSeed struct {
	ctx context.Context
	err error
}

func (s *posSeed) id(table string, values db.Values) int64 {
	if s.err != nil {
		return 0
	}
	id, err := db.Table(table).InsertGetID(s.ctx, values)
	if err != nil {
		s.err = fmt.Errorf("insert %s: %w", table, err)
	}
	return id
}

func (s *posSeed) add(table string, values db.Values) {
	if s.err != nil {
		return
	}
	if err := db.Table(table).Insert(s.ctx, values); err != nil {
		s.err = fmt.Errorf("insert %s: %w", table, err)
	}
}

func (s *posSeed) find(table, column, value string) int64 {
	if s.err != nil {
		return 0
	}
	id, err := db.Table(table).WhereEq(column, value).Value[int64](s.ctx, "id")
	if err != nil {
		s.err = fmt.Errorf("find %s %s=%s: %w", table, column, value, err)
	}
	return id
}

// owned returns the owner columns every master row of an outlet carries, merged with the row's own fields.
func owned(outlet, division int64, values db.Values) db.Values {
	values["outlet_id"], values["division_id"] = outlet, division
	return values
}

func demoPOS(ctx context.Context) error {
	env := config.From(ctx).App.Env
	if env != config.Local && env != config.Testing {
		return fmt.Errorf("demo POS data may only be seeded in local or testing environments")
	}
	exists, err := db.Table("tr_sales_orders").WhereEq("order_code", "DEMO-FNB-001").Exists(ctx)
	if err != nil || exists {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		s := &posSeed{ctx: ctx}
		seedPOSData(s)
		return s.err
	})
}

func seedPOSData(s *posSeed) {
	fnb := s.find("ms_divisions", "code", "FNB")
	mini := s.find("ms_divisions", "code", "MINIMARKET")
	vape := s.find("ms_divisions", "code", "VAPESTORE")
	fnbOutlet := s.find("ms_outlets", "name", "Outlet Demo F&B")
	miniOutlet := s.find("ms_outlets", "name", "Outlet Demo Retail")
	vapeOutlet := s.find("ms_outlets", "name", "Outlet Demo Vapestore")
	cashier := s.find("cr_users", "email", "cashier@bathi.test")
	stockUser := s.find("cr_users", "email", "stock@bathi.test")
	miniSales := s.find("cr_users", "email", "sales@bathi.test")
	vapeSales := s.find("cr_users", "email", "vape-sales@bathi.test")
	if s.err != nil {
		return
	}

	foodSupplier := s.id("ms_suppliers", owned(fnbOutlet, fnb, db.Values{"code": "DEMO-COFFEE", "name": "Pemasok Kopi Demo", "city": "Bandung"}))
	retailSupplier := s.id("ms_suppliers", owned(miniOutlet, mini, db.Values{"code": "DEMO-DISTRIBUTOR", "name": "Distributor Retail Demo", "city": "Jakarta"}))
	vapeSupplier := s.id("ms_suppliers", owned(vapeOutlet, vape, db.Values{"code": "DEMO-DISTRIBUTOR", "name": "Distributor Vapestore Demo", "city": "Jakarta"}))
	coffeeCategory := s.id("ms_categories", owned(fnbOutlet, fnb, db.Values{"code": "DEMO-COFFEE", "name": "Minuman Kopi"}))
	mealCategory := s.id("ms_categories", owned(fnbOutlet, fnb, db.Values{"code": "DEMO-MEAL", "name": "Makanan F&B"}))
	retailCategory := s.id("ms_categories", owned(miniOutlet, mini, db.Values{"code": "DEMO-DRINK", "name": "Minuman Kemasan"}))
	groceryCategory := s.id("ms_categories", owned(miniOutlet, mini, db.Values{"code": "DEMO-GROCERY", "name": "Sembako & Roti"}))
	vapeCategory := s.id("ms_categories", owned(vapeOutlet, vape, db.Values{"code": "DEMO-VAPE", "name": "Liquid Vape"}))
	coffeeItem := s.id("ms_items", owned(fnbOutlet, fnb, db.Values{"category_id": coffeeCategory, "code": "DEMO-KOPI-SUSU", "name": "Kopi Susu", "kind": "MENU"}))
	mealItem := s.id("ms_items", owned(fnbOutlet, fnb, db.Values{"category_id": mealCategory, "code": "DEMO-NASI-GORENG", "name": "Nasi Goreng", "kind": "MENU"}))
	waterItem := s.id("ms_items", owned(miniOutlet, mini, db.Values{"category_id": retailCategory, "code": "DEMO-AIR-MINERAL", "name": "Air Mineral 600 ml", "kind": "RETAIL"}))
	breadItem := s.id("ms_items", owned(miniOutlet, mini, db.Values{"category_id": groceryCategory, "code": "DEMO-ROTI-TAWAR", "name": "Roti Tawar", "kind": "RETAIL"}))
	vapeItem := s.id("ms_items", owned(vapeOutlet, vape, db.Values{"category_id": vapeCategory, "code": "DEMO-LIQUID-30", "name": "Liquid Vape 30 ml", "kind": "RETAIL"}))
	podItem := s.id("ms_items", owned(vapeOutlet, vape, db.Values{"category_id": vapeCategory, "code": "DEMO-POD-KIT", "name": "Pod Kit", "kind": "RETAIL"}))
	coffee := s.id("ms_item_variants", owned(fnbOutlet, fnb, db.Values{"item_id": coffeeItem, "code": "CUP", "name": "Cup Reguler", "sku": "DEMO-KOPI-CUP", "track_stock": true}))
	meal := s.id("ms_item_variants", owned(fnbOutlet, fnb, db.Values{"item_id": mealItem, "code": "PORTION", "name": "Porsi", "sku": "DEMO-NASI-PORTION", "track_stock": true}))
	water := s.id("ms_item_variants", owned(miniOutlet, mini, db.Values{"item_id": waterItem, "code": "BOTTLE", "name": "Botol 600 ml", "sku": "DEMO-AIR-600", "barcode": "8990000000600", "track_stock": true}))
	bread := s.id("ms_item_variants", owned(miniOutlet, mini, db.Values{"item_id": breadItem, "code": "PACK", "name": "Bungkus", "sku": "DEMO-ROTI-PACK", "barcode": "8990000000123", "track_stock": true}))
	liquid := s.id("ms_item_variants", owned(vapeOutlet, vape, db.Values{"item_id": vapeItem, "code": "30ML", "name": "Botol 30 ml", "sku": "DEMO-LIQUID-30", "barcode": "8990000000030", "track_stock": true}))
	pod := s.id("ms_item_variants", owned(vapeOutlet, vape, db.Values{"item_id": podItem, "code": "KIT", "name": "Starter Kit", "sku": "DEMO-POD-KIT", "barcode": "8990000000456", "track_stock": true}))
	beans := s.id("ms_stock_items", owned(fnbOutlet, fnb, db.Values{"code": "DEMO-BEANS", "name": "Biji Kopi", "base_unit_code": "KG"}))
	milk := s.id("ms_stock_items", owned(fnbOutlet, fnb, db.Values{"code": "DEMO-MILK", "name": "Susu Segar", "base_unit_code": "LITER"}))
	rice := s.id("ms_stock_items", owned(fnbOutlet, fnb, db.Values{"code": "DEMO-RICE", "name": "Beras", "base_unit_code": "KG"}))
	waterStock := s.id("ms_stock_items", owned(miniOutlet, mini, db.Values{"code": "DEMO-WATER", "name": "Air Mineral 600 ml", "base_unit_code": "PCS"}))
	breadStock := s.id("ms_stock_items", owned(miniOutlet, mini, db.Values{"code": "DEMO-BREAD", "name": "Roti Tawar", "base_unit_code": "PCS"}))
	liquidStock := s.id("ms_stock_items", owned(vapeOutlet, vape, db.Values{"code": "DEMO-LIQUID", "name": "Liquid Vape 30 ml", "base_unit_code": "PCS"}))
	podStock := s.id("ms_stock_items", owned(vapeOutlet, vape, db.Values{"code": "DEMO-POD", "name": "Pod Kit", "base_unit_code": "PCS"}))
	for _, row := range []struct {
		outlet, variant, stock int64
		qty                    string
	}{{fnbOutlet, coffee, beans, "0.020000"}, {fnbOutlet, coffee, milk, "0.200000"}, {fnbOutlet, meal, rice, "0.150000"},
		{miniOutlet, water, waterStock, "1"}, {miniOutlet, bread, breadStock, "1"},
		{vapeOutlet, liquid, liquidStock, "1"}, {vapeOutlet, pod, podStock, "1"}} {
		s.add("ms_variant_components", db.Values{"outlet_id": row.outlet, "variant_id": row.variant, "stock_item_id": row.stock, "qty_per_sale": row.qty})
	}
	modifierGroup := s.id("ms_modifier_groups", db.Values{"variant_id": coffee, "name": "Tambahan", "max_choices": 2})
	modifier := s.id("ms_modifier_options", db.Values{"group_id": modifierGroup, "name": "Extra Shot", "price_delta": "2000.00"})
	for _, row := range []struct {
		outlet, division, variant int64
		channel, amount           string
	}{
		{fnbOutlet, fnb, coffee, "DINE_IN", "18000.00"},
		{fnbOutlet, fnb, meal, "DINE_IN", "28000.00"},
		{miniOutlet, mini, water, "WALK_IN", "5000.00"},
		{miniOutlet, mini, bread, "WALK_IN", "18000.00"},
		{vapeOutlet, vape, liquid, "WALK_IN", "90000.00"},
		{vapeOutlet, vape, pod, "WALK_IN", "250000.00"},
	} {
		s.add("ms_variant_prices", db.Values{"outlet_id": row.outlet, "division_id": row.division, "variant_id": row.variant, "channel_code": row.channel, "valid_from": demoDay + " 00:00:00", "amount": row.amount})
	}
	seedPOSOperations(s, posRefs{fnb, mini, vape, fnbOutlet, miniOutlet, vapeOutlet, cashier, stockUser, miniSales, vapeSales, foodSupplier, retailSupplier, vapeSupplier, coffee, water, liquid, modifier, beans, milk, waterStock, liquidStock, rice, breadStock, podStock})
}

type posRefs struct {
	fnb, mini, vape, fnbOutlet, miniOutlet, vapeOutlet, cashier, stockUser, miniSales, vapeSales                      int64
	foodSupplier, retailSupplier, vapeSupplier, coffee, water, liquid, modifier, beans, milk, waterStock, liquidStock int64
	rice, breadStock, podStock                                                                                        int64
}

func seedPOSOperations(s *posSeed, r posRefs) {
	if s.err != nil {
		return
	}
	fnbStore := s.id("ms_stock_locations", db.Values{"outlet_id": r.fnbOutlet, "division_id": r.fnb, "code": "STORE", "name": "Gudang F&B", "kind": "STORAGE"})
	fnbKitchen := s.id("ms_stock_locations", db.Values{"outlet_id": r.fnbOutlet, "division_id": r.fnb, "code": "KITCHEN", "name": "Dapur", "kind": "KITCHEN", "is_sales_default": true})
	miniShelf := s.id("ms_stock_locations", db.Values{"outlet_id": r.miniOutlet, "division_id": r.mini, "code": "SHELF", "name": "Rak Minimarket", "kind": "RETAIL", "is_sales_default": true})
	miniQuarantine := s.id("ms_stock_locations", db.Values{"outlet_id": r.miniOutlet, "division_id": r.mini, "code": "QUARANTINE", "name": "Karantina Minimarket", "kind": "QUARANTINE"})
	vapeShelf := s.id("ms_stock_locations", db.Values{"outlet_id": r.vapeOutlet, "division_id": r.vape, "code": "SHELF", "name": "Rak Vapestore", "kind": "RETAIL", "is_sales_default": true})
	s.movement(fnbKitchen, r.rice, "OPENING", r.rice, "5", "14000.00", "08:00:00")
	s.movement(miniShelf, r.breadStock, "OPENING", r.breadStock, "12", "12000.00", "08:00:00")
	s.movement(vapeShelf, r.podStock, "OPENING", r.podStock, "5", "175000.00", "08:00:00")
	fnbRegister := s.id("ms_cash_registers", db.Values{"outlet_id": r.fnbOutlet, "division_id": r.fnb, "code": "FNB-01", "name": "Kas F&B"})
	miniRegister := s.id("ms_cash_registers", db.Values{"outlet_id": r.miniOutlet, "division_id": r.mini, "code": "MINI-01", "name": "Kas Minimarket"})
	vapeRegister := s.id("ms_cash_registers", db.Values{"outlet_id": r.vapeOutlet, "division_id": r.vape, "code": "VAPE-01", "name": "Kas Vapestore"})
	fnbShift := s.id("tr_cashier_shifts", db.Values{"cash_register_id": fnbRegister, "opened_by_user_id": r.cashier, "closed_by_user_id": r.cashier, "opened_at": demoDay + " 08:00:00", "closed_at": demoDay + " 18:00:00", "opening_cash": "100000.00", "counted_cash": "124000.00", "status": "CLOSED"})
	miniShift := s.id("tr_cashier_shifts", db.Values{"cash_register_id": miniRegister, "opened_by_user_id": r.miniSales, "closed_by_user_id": r.miniSales, "opened_at": demoDay + " 08:00:00", "closed_at": demoDay + " 18:00:00", "opening_cash": "50000.00", "counted_cash": "60000.00", "status": "CLOSED"})
	vapeShift := s.id("tr_cashier_shifts", db.Values{"cash_register_id": vapeRegister, "opened_by_user_id": r.vapeSales, "closed_by_user_id": r.vapeSales, "opened_at": demoDay + " 08:00:00", "closed_at": demoDay + " 18:00:00", "opening_cash": "30000.00", "counted_cash": "30000.00", "status": "CLOSED"})
	s.add("tr_cashier_cash_movements", db.Values{"cashier_shift_id": fnbShift, "movement_type": "CASH_IN", "amount": "10000.00", "reason": "Tambahan modal", "moved_at": demoDay + " 09:00:00", "created_by_user_id": r.cashier, "idempotency_key": "DEMO-CASH-IN"})
	s.add("tr_cashier_cash_movements", db.Values{"cashier_shift_id": fnbShift, "movement_type": "CASH_OUT", "amount": "5000.00", "reason": "Setor kas", "moved_at": demoDay + " 17:00:00", "created_by_user_id": r.cashier, "idempotency_key": "DEMO-CASH-OUT"})

	fnbPO := s.id("tr_purchase_orders", db.Values{"outlet_id": r.fnbOutlet, "division_id": r.fnb, "supplier_id": r.foodSupplier, "po_number": "DEMO-PO-FNB-001", "ordered_at": demoDay + " 08:10:00", "created_by": r.stockUser, "status": "RECEIVED"})
	fnbPOLine := s.id("tr_purchase_order_lines", db.Values{"po_id": fnbPO, "line_no": 1, "stock_item_id": r.beans, "ordered_qty": "10", "purchase_unit_code": "KG", "base_qty_per_unit": "1", "unit_cost": "100000.00"})
	fnbReceipt := s.id("tr_goods_receipts", db.Values{"po_id": fnbPO, "location_id": fnbStore, "receipt_no": "DEMO-GR-FNB-001", "received_at": demoDay + " 08:30:00", "received_by": r.stockUser})
	fnbReceiptLine := s.id("tr_goods_receipt_lines", db.Values{"receipt_id": fnbReceipt, "po_line_id": fnbPOLine, "accepted_base_qty": "10", "unit_cost": "100000.00"})
	s.movement(fnbStore, r.beans, "PO_RECEIPT", fnbReceiptLine, "10", "100000.00", "08:30:00")
	s.movement(fnbKitchen, r.milk, "OPENING", r.milk, "5", "18000.00", "08:00:00")
	fnbTransfer := s.id("tr_stock_transfers", db.Values{"transfer_no": "DEMO-TR-FNB-001", "division_id": r.fnb, "from_location_id": fnbStore, "to_location_id": fnbKitchen, "requested_at": demoDay + " 08:35:00", "sent_at": demoDay + " 08:40:00", "status": "RECEIVED"})
	fnbTransferLine := s.id("tr_stock_transfer_lines", db.Values{"transfer_id": fnbTransfer, "stock_item_id": r.beans, "to_stock_item_id": r.beans, "requested_qty": "2", "sent_qty": "2"})
	fnbTransferReceipt := s.id("tr_stock_transfer_receipts", db.Values{"transfer_id": fnbTransfer, "receipt_no": "DEMO-TRR-FNB-001", "received_at": demoDay + " 08:50:00"})
	fnbTransferReceiptLine := s.id("tr_stock_transfer_receipt_lines", db.Values{"receipt_id": fnbTransferReceipt, "transfer_line_id": fnbTransferLine, "received_qty": "2"})
	s.movement(fnbStore, r.beans, "TRANSFER_SEND", fnbTransferLine, "-2", "100000.00", "08:40:00")
	s.movement(fnbKitchen, r.beans, "TRANSFER_RECEIPT", fnbTransferReceiptLine, "2", "100000.00", "08:50:00")

	miniPO := s.id("tr_purchase_orders", db.Values{"outlet_id": r.miniOutlet, "division_id": r.mini, "supplier_id": r.retailSupplier, "po_number": "DEMO-PO-MINI-001", "ordered_at": demoDay + " 08:10:00", "created_by": r.miniSales, "status": "RECEIVED"})
	miniPOLine := s.id("tr_purchase_order_lines", db.Values{"po_id": miniPO, "line_no": 1, "stock_item_id": r.waterStock, "ordered_qty": "24", "purchase_unit_code": "PCS", "base_qty_per_unit": "1", "unit_cost": "3000.00"})
	miniReceipt := s.id("tr_goods_receipts", db.Values{"po_id": miniPO, "location_id": miniShelf, "receipt_no": "DEMO-GR-MINI-001", "received_at": demoDay + " 08:30:00", "received_by": r.miniSales})
	miniReceiptLine := s.id("tr_goods_receipt_lines", db.Values{"receipt_id": miniReceipt, "po_line_id": miniPOLine, "accepted_base_qty": "24", "unit_cost": "3000.00"})
	s.movement(miniShelf, r.waterStock, "PO_RECEIPT", miniReceiptLine, "24", "3000.00", "08:30:00")

	vapePO := s.id("tr_purchase_orders", db.Values{"outlet_id": r.vapeOutlet, "division_id": r.vape, "supplier_id": r.vapeSupplier, "po_number": "DEMO-PO-VAPE-001", "ordered_at": demoDay + " 08:10:00", "created_by": r.vapeSales, "status": "RECEIVED"})
	vapePOLine := s.id("tr_purchase_order_lines", db.Values{"po_id": vapePO, "line_no": 1, "stock_item_id": r.liquidStock, "ordered_qty": "10", "purchase_unit_code": "PCS", "base_qty_per_unit": "1", "unit_cost": "60000.00"})
	vapeReceipt := s.id("tr_goods_receipts", db.Values{"po_id": vapePO, "location_id": vapeShelf, "receipt_no": "DEMO-GR-VAPE-001", "received_at": demoDay + " 08:30:00", "received_by": r.vapeSales})
	vapeReceiptLine := s.id("tr_goods_receipt_lines", db.Values{"receipt_id": vapeReceipt, "po_line_id": vapePOLine, "accepted_base_qty": "10", "unit_cost": "60000.00"})
	s.movement(vapeShelf, r.liquidStock, "PO_RECEIPT", vapeReceiptLine, "10", "60000.00", "08:30:00")

	fnbOrder := s.id("tr_sales_orders", db.Values{"outlet_id": r.fnbOutlet, "division_id": r.fnb, "cashier_id": r.cashier, "order_code": "DEMO-FNB-001", "invoice_number": "FNB-001", "channel_code": "DINE_IN", "customer_name": "Pelanggan Demo", "ordered_at": demoDay + " 10:00:00", "status": "COMPLETED", "created_shift_id": fnbShift})
	fnbLine := s.id("tr_sales_order_lines", db.Values{"order_id": fnbOrder, "variant_id": r.coffee, "line_no": 1, "item_name": "Kopi Susu", "variant_name": "Cup Reguler", "quantity": "2", "unit_price": "18000.00"})
	s.add("tr_sales_line_modifiers", db.Values{"sales_line_id": fnbLine, "option_id": r.modifier, "name_snapshot": "Extra Shot", "quantity": "1", "price_snapshot": "2000.00"})
	fnbPayment := s.id("tr_payments", db.Values{"order_id": fnbOrder, "method_code": "CASH", "amount": "38000.00", "tendered_amount": "40000.00", "paid_at": demoDay + " 10:05:00", "cashier_shift_id": fnbShift, "idempotency_key": "DEMO-PAY-FNB-001"})
	s.movement(fnbKitchen, r.beans, "SALE", fnbLine, "-0.04", "100000.00", "10:05:00")
	s.movement(fnbKitchen, r.milk, "SALE", fnbLine, "-0.4", "18000.00", "10:05:00")
	fnbRefund := s.id("tr_refunds", db.Values{"refund_kind": "CUSTOMER", "order_id": fnbOrder, "payment_id": fnbPayment, "method_code": "CASH", "requested_at": demoDay + " 11:00:00", "status": "COMPLETED", "created_by": r.cashier, "cashier_shift_id": fnbShift, "reason": "Pesanan dibatalkan sebagian"})
	s.add("tr_refund_lines", db.Values{"refund_id": fnbRefund, "sales_line_id": fnbLine, "quantity": "1", "amount": "19000.00", "restock": false})
	fnbAdjustment := s.id("tr_stock_adjustments", db.Values{"location_id": fnbKitchen, "adjusted_at": demoDay + " 17:30:00", "reason": "WASTE", "note": "Susu tumpah", "created_by": r.stockUser, "status": "POSTED"})
	fnbAdjustmentLine := s.id("tr_stock_adjustment_lines", db.Values{"adjustment_id": fnbAdjustment, "stock_item_id": r.milk, "recorded_qty": "4.6", "actual_qty": "4.5"})
	s.movement(fnbKitchen, r.milk, "WASTE", fnbAdjustmentLine, "-0.1", "18000.00", "17:30:00")

	miniOrder := s.id("tr_sales_orders", db.Values{"outlet_id": r.miniOutlet, "division_id": r.mini, "cashier_id": r.miniSales, "order_code": "DEMO-MINI-001", "invoice_number": "MINI-001", "channel_code": "WALK_IN", "ordered_at": demoDay + " 10:00:00", "status": "COMPLETED", "created_shift_id": miniShift})
	miniLine := s.id("tr_sales_order_lines", db.Values{"order_id": miniOrder, "variant_id": r.water, "line_no": 1, "item_name": "Air Mineral 600 ml", "variant_name": "Botol 600 ml", "quantity": "3", "unit_price": "5000.00"})
	miniPayment := s.id("tr_payments", db.Values{"order_id": miniOrder, "method_code": "CASH", "amount": "15000.00", "tendered_amount": "20000.00", "paid_at": demoDay + " 10:05:00", "cashier_shift_id": miniShift, "idempotency_key": "DEMO-PAY-MINI-001"})
	s.movement(miniShelf, r.waterStock, "SALE", miniLine, "-3", "3000.00", "10:05:00")
	miniRefund := s.id("tr_refunds", db.Values{"refund_kind": "CUSTOMER", "order_id": miniOrder, "payment_id": miniPayment, "method_code": "CASH", "requested_at": demoDay + " 11:00:00", "status": "COMPLETED", "created_by": r.miniSales, "cashier_shift_id": miniShift, "reason": "Kemasan utuh"})
	miniRefundLine := s.id("tr_refund_lines", db.Values{"refund_id": miniRefund, "sales_line_id": miniLine, "quantity": "1", "amount": "5000.00", "restock": true})
	s.movement(miniShelf, r.waterStock, "REFUND", miniRefundLine, "1", "3000.00", "11:00:00")

	quarantineTransfer := s.id("tr_stock_transfers", db.Values{"transfer_no": "DEMO-TR-MINI-EXPIRED", "division_id": r.mini, "from_location_id": miniShelf, "to_location_id": miniQuarantine, "requested_at": demoDay + " 14:00:00", "sent_at": demoDay + " 14:10:00", "status": "RECEIVED"})
	quarantineLine := s.id("tr_stock_transfer_lines", db.Values{"transfer_id": quarantineTransfer, "stock_item_id": r.waterStock, "to_stock_item_id": r.waterStock, "requested_qty": "1", "sent_qty": "1"})
	quarantineReceipt := s.id("tr_stock_transfer_receipts", db.Values{"transfer_id": quarantineTransfer, "receipt_no": "DEMO-TRR-MINI-EXPIRED", "received_at": demoDay + " 14:20:00"})
	quarantineReceiptLine := s.id("tr_stock_transfer_receipt_lines", db.Values{"receipt_id": quarantineReceipt, "transfer_line_id": quarantineLine, "received_qty": "1"})
	s.movement(miniShelf, r.waterStock, "TRANSFER_SEND", quarantineLine, "-1", "3000.00", "14:10:00")
	s.movement(miniQuarantine, r.waterStock, "TRANSFER_RECEIPT", quarantineReceiptLine, "1", "3000.00", "14:20:00")
	purchaseRefund := s.id("tr_refunds", db.Values{"refund_kind": "PURCHASE", "purchase_order_id": miniPO, "source_location_id": miniQuarantine, "return_reason_code": "EXPIRED", "requested_at": demoDay + " 14:30:00", "disposition_type": "RETURN_SUPPLIER", "shipped_at": demoDay + " 15:00:00", "settled_at": demoDay + " 16:00:00", "evidence_reference": "DEMO-SJ-001", "settlement_type": "CREDIT", "status": "SETTLED", "created_by": r.miniSales})
	purchaseRefundLine := s.id("tr_refund_lines", db.Values{"refund_id": purchaseRefund, "goods_receipt_line_id": miniReceiptLine, "quantity": "1", "amount": "3000.00"})
	s.movement(miniQuarantine, r.waterStock, "PURCHASE_RETURN", purchaseRefundLine, "-1", "3000.00", "15:00:00")

	vapeOrder := s.id("tr_sales_orders", db.Values{"outlet_id": r.vapeOutlet, "division_id": r.vape, "cashier_id": r.vapeSales, "order_code": "DEMO-VAPE-001", "invoice_number": "VAPE-001", "channel_code": "WALK_IN", "ordered_at": demoDay + " 10:00:00", "status": "COMPLETED", "created_shift_id": vapeShift})
	vapeLine := s.id("tr_sales_order_lines", db.Values{"order_id": vapeOrder, "variant_id": r.liquid, "line_no": 1, "item_name": "Liquid Vape 30 ml", "variant_name": "Botol 30 ml", "quantity": "1", "unit_price": "90000.00"})
	s.id("tr_payments", db.Values{"order_id": vapeOrder, "method_code": "QRIS", "amount": "90000.00", "paid_at": demoDay + " 10:05:00", "cashier_shift_id": vapeShift, "idempotency_key": "DEMO-PAY-VAPE-001"})
	s.movement(vapeShelf, r.liquidStock, "SALE", vapeLine, "-1", "60000.00", "10:05:00")
}

func (s *posSeed) movement(location, stock int64, source string, sourceLine int64, delta, cost, at string) {
	if s.err != nil {
		return
	}
	outlet, err := db.SelectOne[int64](s.ctx, "SELECT outlet_id FROM ms_stock_locations WHERE id=?", location)
	if err != nil {
		s.err = fmt.Errorf("find outlet of location %d: %w", location, err)
		return
	}
	s.add("tr_stock_movements", db.Values{"outlet_id": outlet, "location_id": location, "stock_item_id": stock, "occurred_at": demoDay + " " + at, "source_type": source, "source_line_id": sourceLine, "quantity_delta": delta, "unit_cost": cost})
}
