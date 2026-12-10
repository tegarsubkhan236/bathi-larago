package migrations

import (
	"context"
	"go.laravel.com/db"
)

func otimMigration001(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_suppliers (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 code VARCHAR(40) NOT NULL,
 name VARCHAR(160) NOT NULL, address VARCHAR(500) NULL, city VARCHAR(100) NULL,
 state VARCHAR(100) NULL, postal_code VARCHAR(16) NULL,
 phone VARCHAR(40) NULL, email VARCHAR(190) NULL,
 active BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE(outlet_id,code), UNIQUE(id,outlet_id),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration002(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_categories (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 code VARCHAR(40) NOT NULL, name VARCHAR(120) NOT NULL,
 active BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE(outlet_id,code), UNIQUE(id,outlet_id),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration003(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_items (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 category_id BIGINT UNSIGNED NULL, code VARCHAR(64) NOT NULL,
 name VARCHAR(180) NOT NULL, brand_name VARCHAR(120) NULL,
 kind VARCHAR(16) NOT NULL, active BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE(outlet_id,code), UNIQUE(id,outlet_id),
 CHECK(kind IN ('RETAIL','MENU','SERVICE','INGREDIENT')),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id),
 FOREIGN KEY(category_id,outlet_id) REFERENCES ms_categories(id,outlet_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration004(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_item_variants (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 item_id BIGINT UNSIGNED NOT NULL,
 code VARCHAR(64) NOT NULL, name VARCHAR(120) NOT NULL DEFAULT 'Default',
 sku VARCHAR(100) NULL, barcode VARCHAR(100) NULL,
 external_variant_id VARCHAR(100) NULL,
 sales_unit_code VARCHAR(20) NOT NULL DEFAULT 'PCS',
 track_stock BOOLEAN NOT NULL DEFAULT FALSE,
 stock_alert_qty DECIMAL(18,4) NULL, active BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE(item_id,code), UNIQUE(outlet_id,sku), UNIQUE(outlet_id,barcode),
 UNIQUE(outlet_id,external_variant_id), UNIQUE(id,outlet_id),
 CHECK(stock_alert_qty IS NULL OR stock_alert_qty >= 0),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id),
 FOREIGN KEY(item_id,outlet_id) REFERENCES ms_items(id,outlet_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration006(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_stock_items (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 code VARCHAR(100) NOT NULL, name VARCHAR(180) NOT NULL,
 base_unit_code VARCHAR(20) NOT NULL DEFAULT 'PCS',
 active BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE(outlet_id,code), UNIQUE(id,outlet_id),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration007(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_variant_components (
 outlet_id BIGINT UNSIGNED NOT NULL,
 variant_id BIGINT UNSIGNED NOT NULL, stock_item_id BIGINT UNSIGNED NOT NULL,
 qty_per_sale DECIMAL(18,6) NOT NULL,
 PRIMARY KEY(variant_id,stock_item_id), CHECK(qty_per_sale > 0),
 FOREIGN KEY(variant_id,outlet_id) REFERENCES ms_item_variants(id,outlet_id),
 FOREIGN KEY(stock_item_id,outlet_id) REFERENCES ms_stock_items(id,outlet_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration008(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_modifier_groups (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 variant_id BIGINT UNSIGNED NOT NULL, name VARCHAR(120) NOT NULL,
 min_choices SMALLINT UNSIGNED NOT NULL DEFAULT 0,
 max_choices SMALLINT UNSIGNED NOT NULL DEFAULT 1,
 UNIQUE(variant_id,name), CHECK(max_choices >= min_choices),
 FOREIGN KEY(variant_id) REFERENCES ms_item_variants(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration009(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_modifier_options (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 group_id BIGINT UNSIGNED NOT NULL, name VARCHAR(120) NOT NULL,
 price_delta DECIMAL(18,2) NOT NULL DEFAULT 0,
 UNIQUE(group_id,name), FOREIGN KEY(group_id) REFERENCES ms_modifier_groups(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration010(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_variant_prices (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 variant_id BIGINT UNSIGNED NOT NULL,
 channel_code VARCHAR(64) NOT NULL, min_quantity DECIMAL(18,4) NOT NULL DEFAULT 1,
 valid_from DATETIME(6) NOT NULL,
 valid_until DATETIME(6) NULL, amount DECIMAL(18,2) NOT NULL,
 UNIQUE(outlet_id,division_id,variant_id,channel_code,min_quantity,valid_from),
 CHECK(amount >= 0), CHECK(min_quantity > 0), CHECK(valid_until IS NULL OR valid_until > valid_from),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id),
 FOREIGN KEY(variant_id,outlet_id) REFERENCES ms_item_variants(id,outlet_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration011(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_sales_orders (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 cashier_id BIGINT UNSIGNED NULL,
 order_code VARCHAR(80) NOT NULL UNIQUE, invoice_number VARCHAR(80) NULL,
 channel_code VARCHAR(64) NOT NULL, customer_name VARCHAR(160) NULL,
 ordered_at DATETIME(6) NOT NULL, status VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
 UNIQUE(outlet_id,invoice_number), UNIQUE(id,outlet_id), KEY(outlet_id,ordered_at),
 CHECK(status IN ('DRAFT','COMPLETED','VOID')),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id),
 FOREIGN KEY(cashier_id) REFERENCES cr_users(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration012(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_sales_order_lines (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 order_id BIGINT UNSIGNED NOT NULL, variant_id BIGINT UNSIGNED NULL,
 line_no SMALLINT UNSIGNED NOT NULL, item_name VARCHAR(180) NOT NULL,
 variant_name VARCHAR(120) NULL, sku_snapshot VARCHAR(100) NULL,
 barcode_snapshot VARCHAR(100) NULL, quantity DECIMAL(18,4) NOT NULL,
 unit_price DECIMAL(18,2) NOT NULL,
 discount_amount DECIMAL(18,2) NOT NULL DEFAULT 0,
 gratuity_amount DECIMAL(18,2) NOT NULL DEFAULT 0,
 tax_amount DECIMAL(18,2) NOT NULL DEFAULT 0,
 UNIQUE(order_id,line_no), UNIQUE(id,order_id),
 CHECK(quantity > 0 AND unit_price >= 0 AND discount_amount >= 0
 AND gratuity_amount >= 0 AND tax_amount >= 0),
 FOREIGN KEY(order_id) REFERENCES tr_sales_orders(id),
 FOREIGN KEY(variant_id) REFERENCES ms_item_variants(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration013(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_sales_line_modifiers (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 sales_line_id BIGINT UNSIGNED NOT NULL, option_id BIGINT UNSIGNED NULL,
 name_snapshot VARCHAR(120) NOT NULL,
 quantity DECIMAL(18,4) NOT NULL DEFAULT 1,
 price_snapshot DECIMAL(18,2) NOT NULL,
 CHECK(quantity > 0), FOREIGN KEY(sales_line_id) REFERENCES tr_sales_order_lines(id),
 FOREIGN KEY(option_id) REFERENCES ms_modifier_options(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration014(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_payments (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY, order_id BIGINT UNSIGNED NOT NULL,
 method_code VARCHAR(40) NOT NULL, amount DECIMAL(18,2) NOT NULL,
 paid_at DATETIME(6) NOT NULL, external_reference VARCHAR(120) NULL,
 idempotency_key VARCHAR(100) NULL UNIQUE,
 CHECK(amount > 0), FOREIGN KEY(order_id) REFERENCES tr_sales_orders(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration015(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_refunds (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 refund_kind VARCHAR(16) NOT NULL,
 order_id BIGINT UNSIGNED NULL, purchase_order_id BIGINT UNSIGNED NULL,
 payment_id BIGINT UNSIGNED NULL,
 source_location_id BIGINT UNSIGNED NULL,
 method_code VARCHAR(40) NULL, settlement_type VARCHAR(16) NULL,
 requested_at DATETIME(6) NOT NULL,
 disposition_type VARCHAR(16) NULL,
 shipped_at DATETIME(6) NULL, destroyed_at DATETIME(6) NULL,
 evidence_reference VARCHAR(255) NULL,
 settled_at DATETIME(6) NULL,
 return_reason_code VARCHAR(24) NULL,
 reason VARCHAR(500) NULL, created_by BIGINT UNSIGNED NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
 external_reference VARCHAR(100) NULL UNIQUE,
 CHECK(refund_kind IN ('CUSTOMER','PURCHASE')),
 CHECK((refund_kind = 'CUSTOMER' AND order_id IS NOT NULL
    AND purchase_order_id IS NULL)
    OR (refund_kind = 'PURCHASE' AND order_id IS NULL
    AND purchase_order_id IS NOT NULL AND source_location_id IS NOT NULL
    AND payment_id IS NULL)),
 CHECK(status IN ('DRAFT','REQUESTED','APPROVED','SHIPPED','DESTROYED',
                  'SETTLED','REJECTED','COMPLETED','VOID')),
 CHECK(return_reason_code IS NULL OR return_reason_code IN
       ('EXPIRED','DAMAGED','OTHER')),
 CHECK(refund_kind <> 'PURCHASE' OR return_reason_code IS NOT NULL),
 CHECK(disposition_type IS NULL OR disposition_type IN ('DESTROY','RETURN_SUPPLIER')),
 CHECK(status <> 'SHIPPED' OR
       (refund_kind = 'PURCHASE' AND disposition_type = 'RETURN_SUPPLIER'
        AND shipped_at IS NOT NULL)),
 CHECK(status <> 'DESTROYED' OR
       (refund_kind = 'PURCHASE' AND disposition_type = 'DESTROY'
        AND destroyed_at IS NOT NULL)),
 CHECK(destroyed_at IS NULL OR
       (disposition_type = 'DESTROY' AND shipped_at IS NULL)),
 CHECK(shipped_at IS NULL OR
       (disposition_type = 'RETURN_SUPPLIER' AND destroyed_at IS NULL)),
 CHECK(settlement_type IS NULL OR settlement_type IN ('CASH','CREDIT','REPLACEMENT')),
 FOREIGN KEY(order_id) REFERENCES tr_sales_orders(id),
 FOREIGN KEY(payment_id) REFERENCES tr_payments(id), FOREIGN KEY(created_by) REFERENCES cr_users(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration016(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_refund_lines (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 refund_id BIGINT UNSIGNED NOT NULL, sales_line_id BIGINT UNSIGNED NULL,
 goods_receipt_line_id BIGINT UNSIGNED NULL,
 quantity DECIMAL(18,4) NOT NULL, amount DECIMAL(18,2) NOT NULL,
 restock BOOLEAN NOT NULL DEFAULT FALSE,
 UNIQUE(refund_id,sales_line_id), UNIQUE(refund_id,goods_receipt_line_id),
 CHECK((sales_line_id IS NOT NULL AND goods_receipt_line_id IS NULL)
    OR (sales_line_id IS NULL AND goods_receipt_line_id IS NOT NULL)),
 CHECK(quantity > 0 AND amount >= 0),
 FOREIGN KEY(refund_id) REFERENCES tr_refunds(id),
 FOREIGN KEY(sales_line_id) REFERENCES tr_sales_order_lines(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration017(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_purchase_orders (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 supplier_id BIGINT UNSIGNED NOT NULL,
 po_number VARCHAR(80) NOT NULL UNIQUE, ordered_at DATETIME(6) NOT NULL,
 created_by BIGINT UNSIGNED NULL, note VARCHAR(500) NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
 CHECK(status IN ('DRAFT','ORDERED','PARTIAL','RECEIVED','CANCELLED')),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id),
 FOREIGN KEY(supplier_id,outlet_id) REFERENCES ms_suppliers(id,outlet_id),
 FOREIGN KEY(created_by) REFERENCES cr_users(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration018(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE tr_refunds ADD CONSTRAINT fk_refunds_purchase_order
 FOREIGN KEY(purchase_order_id) REFERENCES tr_purchase_orders(id)`)
	return err
}

func otimMigration019(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_purchase_order_lines (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 po_id BIGINT UNSIGNED NOT NULL, line_no SMALLINT UNSIGNED NOT NULL,
 stock_item_id BIGINT UNSIGNED NOT NULL, ordered_qty DECIMAL(18,4) NOT NULL,
 purchase_unit_code VARCHAR(20) NOT NULL, base_qty_per_unit DECIMAL(18,6) NOT NULL,
 unit_cost DECIMAL(18,2) NOT NULL,
 UNIQUE(po_id,line_no), CHECK(ordered_qty > 0 AND base_qty_per_unit > 0 AND unit_cost >= 0),
 FOREIGN KEY(po_id) REFERENCES tr_purchase_orders(id),
 FOREIGN KEY(stock_item_id) REFERENCES ms_stock_items(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration020(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_stock_locations (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL, division_id BIGINT UNSIGNED NOT NULL,
 code VARCHAR(40) NOT NULL, name VARCHAR(120) NOT NULL,
 kind VARCHAR(16) NOT NULL DEFAULT 'STORAGE',
 active BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE(outlet_id,division_id,code), UNIQUE(id,division_id), UNIQUE(id,outlet_id),
 CHECK(kind IN ('STORAGE','RETAIL','KITCHEN','QUARANTINE')),
 FOREIGN KEY(outlet_id) REFERENCES ms_outlets(id),
 FOREIGN KEY(outlet_id,division_id) REFERENCES ms_outlets(id,business_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration021(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE tr_refunds ADD CONSTRAINT fk_refunds_source_location
 FOREIGN KEY(source_location_id) REFERENCES ms_stock_locations(id)`)
	return err
}

func otimMigration022(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_goods_receipts (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 po_id BIGINT UNSIGNED NOT NULL, location_id BIGINT UNSIGNED NOT NULL,
 receipt_no VARCHAR(80) NOT NULL, received_at DATETIME(6) NOT NULL,
 received_by BIGINT UNSIGNED NULL, UNIQUE(po_id,receipt_no),
 FOREIGN KEY(po_id) REFERENCES tr_purchase_orders(id),
 FOREIGN KEY(location_id) REFERENCES ms_stock_locations(id),
 FOREIGN KEY(received_by) REFERENCES cr_users(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration023(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_goods_receipt_lines (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 receipt_id BIGINT UNSIGNED NOT NULL, po_line_id BIGINT UNSIGNED NOT NULL,
 accepted_base_qty DECIMAL(18,6) NOT NULL,
 rejected_base_qty DECIMAL(18,6) NOT NULL DEFAULT 0,
 unit_cost DECIMAL(18,2) NOT NULL,
 UNIQUE(receipt_id,po_line_id),
 CHECK(accepted_base_qty >= 0 AND rejected_base_qty >= 0
 AND accepted_base_qty + rejected_base_qty > 0 AND unit_cost >= 0),
 FOREIGN KEY(receipt_id) REFERENCES tr_goods_receipts(id),
 FOREIGN KEY(po_line_id) REFERENCES tr_purchase_order_lines(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration024(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE tr_refund_lines ADD CONSTRAINT fk_refund_lines_goods_receipt_line
 FOREIGN KEY(goods_receipt_line_id) REFERENCES tr_goods_receipt_lines(id)`)
	return err
}

func otimMigration025(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_stock_transfers (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 transfer_no VARCHAR(80) NOT NULL UNIQUE,
 division_id BIGINT UNSIGNED NOT NULL,
 from_location_id BIGINT UNSIGNED NOT NULL,
 to_location_id BIGINT UNSIGNED NOT NULL,
 requested_at DATETIME(6) NOT NULL, sent_at DATETIME(6) NULL,
 note VARCHAR(500) NULL, status VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
 CHECK(from_location_id <> to_location_id),
 CHECK(status IN ('DRAFT','SENT','PARTIAL','RECEIVED','CANCELLED')),
 FOREIGN KEY(from_location_id,division_id) REFERENCES ms_stock_locations(id,division_id),
 FOREIGN KEY(to_location_id,division_id) REFERENCES ms_stock_locations(id,division_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration026(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_stock_transfer_lines (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 transfer_id BIGINT UNSIGNED NOT NULL, stock_item_id BIGINT UNSIGNED NOT NULL,
 to_stock_item_id BIGINT UNSIGNED NOT NULL,
 requested_qty DECIMAL(18,6) NOT NULL, sent_qty DECIMAL(18,6) NULL,
 UNIQUE(transfer_id,stock_item_id),
 CHECK(requested_qty > 0 AND (sent_qty IS NULL OR sent_qty >= 0)),
 FOREIGN KEY(transfer_id) REFERENCES tr_stock_transfers(id),
 FOREIGN KEY(stock_item_id) REFERENCES ms_stock_items(id),
 FOREIGN KEY(to_stock_item_id) REFERENCES ms_stock_items(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration027(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_stock_transfer_receipts (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 transfer_id BIGINT UNSIGNED NOT NULL,
 receipt_no VARCHAR(80) NOT NULL, received_at DATETIME(6) NOT NULL,
 UNIQUE(transfer_id,receipt_no),
 FOREIGN KEY(transfer_id) REFERENCES tr_stock_transfers(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration028(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_stock_transfer_receipt_lines (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 receipt_id BIGINT UNSIGNED NOT NULL,
 transfer_line_id BIGINT UNSIGNED NOT NULL,
 received_qty DECIMAL(18,6) NOT NULL,
 UNIQUE(receipt_id,transfer_line_id), CHECK(received_qty > 0),
 FOREIGN KEY(receipt_id) REFERENCES tr_stock_transfer_receipts(id),
 FOREIGN KEY(transfer_line_id) REFERENCES tr_stock_transfer_lines(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration029(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_stock_adjustments (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 location_id BIGINT UNSIGNED NOT NULL, adjusted_at DATETIME(6) NOT NULL,
 reason VARCHAR(40) NOT NULL, note VARCHAR(500) NULL,
 created_by BIGINT UNSIGNED NULL, status VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
 CHECK(status IN ('DRAFT','POSTED','VOID')),
 FOREIGN KEY(location_id) REFERENCES ms_stock_locations(id),
 FOREIGN KEY(created_by) REFERENCES cr_users(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration030(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_stock_adjustment_lines (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 adjustment_id BIGINT UNSIGNED NOT NULL, stock_item_id BIGINT UNSIGNED NOT NULL,
 recorded_qty DECIMAL(18,6) NOT NULL, actual_qty DECIMAL(18,6) NOT NULL,
 UNIQUE(adjustment_id,stock_item_id), CHECK(actual_qty >= 0),
 FOREIGN KEY(adjustment_id) REFERENCES tr_stock_adjustments(id),
 FOREIGN KEY(stock_item_id) REFERENCES ms_stock_items(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration031(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_stock_movements (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL,
 location_id BIGINT UNSIGNED NOT NULL, stock_item_id BIGINT UNSIGNED NOT NULL,
 occurred_at DATETIME(6) NOT NULL,
 source_type VARCHAR(30) NOT NULL, source_line_id BIGINT UNSIGNED NOT NULL,
 quantity_delta DECIMAL(18,6) NOT NULL, unit_cost DECIMAL(18,2) NULL,
 UNIQUE(source_type,source_line_id,location_id,stock_item_id),
 KEY ix_stock_movements_balance(location_id,stock_item_id,occurred_at),
 CHECK(quantity_delta <> 0),
 CHECK(source_type IN ('OPENING','SALE','REFUND','PO_RECEIPT','TRANSFER_SEND',
 'TRANSFER_RECEIPT','PURCHASE_RETURN','EXPIRED_DESTROY','RETURN_REVERSAL',
 'ADJUSTMENT','WASTE')),
 FOREIGN KEY(location_id,outlet_id) REFERENCES ms_stock_locations(id,outlet_id),
 FOREIGN KEY(stock_item_id,outlet_id) REFERENCES ms_stock_items(id,outlet_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration032(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE VIEW v_tr_stock_on_hand AS
 SELECT location_id,stock_item_id,SUM(quantity_delta) AS quantity_on_hand
 FROM tr_stock_movements GROUP BY location_id,stock_item_id`)
	return err
}

func otimMigration033(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE ms_cash_registers (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 outlet_id BIGINT UNSIGNED NOT NULL,
 division_id BIGINT UNSIGNED NOT NULL,
 code VARCHAR(40) NOT NULL,
 name VARCHAR(120) NOT NULL,
 active BOOLEAN NOT NULL DEFAULT TRUE,
 UNIQUE KEY uq_cash_register_identity (outlet_id,division_id,code),
 FOREIGN KEY (outlet_id,division_id)
  REFERENCES ms_outlets(id,business_id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration034(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_cashier_shifts (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 cash_register_id BIGINT UNSIGNED NOT NULL,
 opened_by_user_id BIGINT UNSIGNED NOT NULL,
 closed_by_user_id BIGINT UNSIGNED NULL,
 opened_at DATETIME(6) NOT NULL,
 closed_at DATETIME(6) NULL,
 opening_cash DECIMAL(18,2) NOT NULL DEFAULT 0,
 counted_cash DECIMAL(18,2) NULL,
 status VARCHAR(12) NOT NULL DEFAULT 'OPEN',
 notes VARCHAR(500) NULL,

 open_slot TINYINT AS (IF(status = 'OPEN', 1, NULL)) PERSISTENT,
 UNIQUE KEY uq_one_open_shift_per_register (cash_register_id,open_slot),
 KEY ix_cashier_shifts_register_opened (cash_register_id,opened_at),
 CHECK(status IN ('OPEN','CLOSED','CANCELLED')),
 CHECK(opening_cash >= 0 AND (counted_cash IS NULL OR counted_cash >= 0)),
 CHECK(closed_at IS NULL OR closed_at >= opened_at),
 CHECK((status = 'OPEN' AND closed_at IS NULL AND counted_cash IS NULL
        AND closed_by_user_id IS NULL)
    OR (status = 'CLOSED' AND closed_at IS NOT NULL
        AND counted_cash IS NOT NULL AND closed_by_user_id IS NOT NULL)
    OR (status = 'CANCELLED' AND closed_at IS NOT NULL
        AND counted_cash IS NULL AND closed_by_user_id IS NOT NULL)),
 FOREIGN KEY(cash_register_id) REFERENCES ms_cash_registers(id),
 FOREIGN KEY(opened_by_user_id) REFERENCES cr_users(id),
 FOREIGN KEY(closed_by_user_id) REFERENCES cr_users(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration035(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE tr_cashier_cash_movements (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 cashier_shift_id BIGINT UNSIGNED NOT NULL,
 movement_type VARCHAR(12) NOT NULL,
 amount DECIMAL(18,2) NOT NULL,
 reason VARCHAR(255) NOT NULL,
 moved_at DATETIME(6) NOT NULL,
 created_by_user_id BIGINT UNSIGNED NOT NULL,
 idempotency_key VARCHAR(100) NULL UNIQUE,
 KEY ix_cash_movements_shift_time (cashier_shift_id,moved_at),
 CHECK(movement_type IN ('CASH_IN','CASH_OUT')),
 CHECK(amount > 0),
 FOREIGN KEY(cashier_shift_id) REFERENCES tr_cashier_shifts(id),
 FOREIGN KEY(created_by_user_id) REFERENCES cr_users(id)
) ENGINE=InnoDB`)
	return err
}

func otimMigration036(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE tr_sales_orders
 ADD COLUMN created_shift_id BIGINT UNSIGNED NULL,
 ADD CONSTRAINT fk_sales_orders_created_shift
  FOREIGN KEY(created_shift_id) REFERENCES tr_cashier_shifts(id)`)
	return err
}

func otimMigration037(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE tr_payments
 ADD COLUMN cashier_shift_id BIGINT UNSIGNED NULL,
 ADD COLUMN tendered_amount DECIMAL(18,2) NULL,
 ADD KEY ix_payments_shift_method (cashier_shift_id,method_code),
 ADD CONSTRAINT ck_payments_tendered_amount
  CHECK(tendered_amount IS NULL OR tendered_amount >= amount),
 ADD CONSTRAINT fk_payments_cashier_shift
  FOREIGN KEY(cashier_shift_id) REFERENCES tr_cashier_shifts(id)`)
	return err
}

func otimMigration038(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE tr_refunds
 ADD COLUMN cashier_shift_id BIGINT UNSIGNED NULL,
 ADD KEY ix_refunds_shift_status (cashier_shift_id,status),
 ADD CONSTRAINT fk_refunds_cashier_shift
  FOREIGN KEY(cashier_shift_id) REFERENCES tr_cashier_shifts(id)`)
	return err
}
