package repositories

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

type ReturnChoice struct {
	DocumentID int64  `db:"document_id" json:"documentId"`
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Remaining  string `json:"remaining"`
	Code       string `json:"code,omitempty"`
	Barcode    string `json:"barcode,omitempty"`
	Category   string `json:"category,omitempty"`
}

const customerReturnRemaining = `l.quantity-COALESCE((SELECT SUM(d.quantity) FROM tr_refund_lines d JOIN tr_refunds f ON f.id=d.refund_id
 WHERE d.sales_line_id=l.id AND f.status NOT IN ('VOID','REJECTED')),0)`

const supplierReturnRemaining = `l.accepted_base_qty-COALESCE((SELECT SUM(d.quantity) FROM tr_refund_lines d JOIN tr_refunds f ON f.id=d.refund_id
 WHERE d.goods_receipt_line_id=l.id AND f.status NOT IN ('VOID','REJECTED')),0)`

func (TransactionsDB) ReturnChoices(ctx context.Context, division int64, outlets []int64, supplier bool) ([]ReturnChoice, error) {
	if len(outlets) == 0 {
		return []ReturnChoice{}, nil
	}
	args := []any{division}
	for _, outlet := range outlets {
		args = append(args, outlet)
	}
	scope := strings.TrimSuffix(strings.Repeat("?,", len(outlets)), ",")
	if supplier {
		return db.Select[ReturnChoice](ctx, `SELECT l.id,p.id AS document_id,CONCAT(g.receipt_no,' / ',i.name,' (',i.base_unit_code,')') AS name,
   CAST(`+supplierReturnRemaining+` AS CHAR) AS remaining,`+stockPickerFields+`
   FROM tr_goods_receipt_lines l JOIN tr_goods_receipts g ON g.id=l.receipt_id
   JOIN tr_purchase_orders p ON p.id=g.po_id JOIN tr_purchase_order_lines pl ON pl.id=l.po_line_id
   JOIN ms_stock_items i ON i.id=pl.stock_item_id
   WHERE p.division_id=? AND p.outlet_id IN (`+scope+`) HAVING remaining+0>0 ORDER BY g.id DESC,l.id`, args...)
	}
	return db.Select[ReturnChoice](ctx, `SELECT l.id,s.id AS document_id,CONCAT(s.order_code,' / ',l.item_name) AS name,
  CAST(`+customerReturnRemaining+` AS CHAR) AS remaining,
  COALESCE(v.sku,i.code,'') AS code, COALESCE(NULLIF(l.barcode_snapshot,''),v.barcode,'') AS barcode,
  COALESCE(cat.name,'') AS category
  FROM tr_sales_order_lines l JOIN tr_sales_orders s ON s.id=l.order_id
  LEFT JOIN ms_item_variants v ON v.id=l.variant_id LEFT JOIN ms_items i ON i.id=v.item_id
  LEFT JOIN ms_categories cat ON cat.id=i.category_id
  WHERE s.division_id=? AND s.outlet_id IN (`+scope+`) AND s.status='COMPLETED'
  AND EXISTS (SELECT 1 FROM tr_payments p WHERE p.order_id=s.id)
  HAVING remaining+0>0 ORDER BY s.id DESC,l.line_no`, args...)
}

type ReturnRequest struct {
	Division, Outlet, Location, User int64
	Number, Reason, ReasonCode       string
	Supplier                         bool
	Items                            []DocumentItem
}

func (r ReturnRequest) Store(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if r.Supplier {
			return r.supplier(ctx)
		}
		orders, err := db.Select[int64](ctx, `SELECT s.id FROM tr_sales_orders s JOIN tr_sales_order_lines l ON l.order_id=s.id
   WHERE s.division_id=? AND s.outlet_id=? AND l.id=? AND s.status='COMPLETED' FOR UPDATE`, r.Division, r.Outlet, r.Items[0].Item)
		if err != nil {
			return err
		}
		if len(orders) != 1 {
			return ErrPurchaseUnavailable
		}
		result, err := db.Exec(ctx, `INSERT INTO tr_refunds(refund_kind,order_id,requested_at,reason,created_by,status,external_reference)
   VALUES ('CUSTOMER',?,CURRENT_TIMESTAMP(6),?,?,'REQUESTED',?)`, orders[0], r.Reason, r.User, r.Number)
		if err != nil {
			return err
		}
		request, err := result.LastInsertId()
		if err != nil {
			return err
		}
		for _, item := range r.Items {
			amounts, err := db.Select[string](ctx, `SELECT CAST(q.amount AS CHAR) FROM (
                SELECT l.order_id,
                  ROUND((`+saleLineTotal+`)*(COALESCE(prior.quantity,0)+CAST(? AS DECIMAL(18,4)))/l.quantity,2)
                  -COALESCE(prior.amount,0) AS amount
                FROM tr_sales_order_lines l
                LEFT JOIN (
                  SELECT d.sales_line_id,SUM(d.quantity) AS quantity,SUM(d.amount) AS amount
                  FROM tr_refund_lines d JOIN tr_refunds f ON f.id=d.refund_id
                  WHERE d.sales_line_id=? AND f.status NOT IN ('VOID','REJECTED')
                  GROUP BY d.sales_line_id
                ) prior ON prior.sales_line_id=l.id
                WHERE l.id=? AND l.order_id=? AND l.quantity-COALESCE(prior.quantity,0)>=CAST(? AS DECIMAL(18,4))
            ) q WHERE q.amount>0 AND q.amount<=
                COALESCE((SELECT SUM(p.amount) FROM tr_payments p WHERE p.order_id=q.order_id),0)
                -COALESCE((SELECT SUM(d.amount) FROM tr_refund_lines d JOIN tr_refunds f ON f.id=d.refund_id
                  WHERE f.order_id=q.order_id AND f.status NOT IN ('VOID','REJECTED')),0)`,
				item.Quantity, item.Item, item.Item, orders[0], item.Quantity)
			if err != nil {
				return err
			}
			if len(amounts) != 1 {
				return ErrPurchaseUnavailable
			}
			_, err = db.Exec(ctx, `INSERT INTO tr_refund_lines(refund_id,sales_line_id,quantity,amount,restock)
   VALUES (?,?,?,?,0)`, request, item.Item, item.Quantity, amounts[0])
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (r ReturnRequest) supplier(ctx context.Context) error {
	locations, err := db.Select[int64](ctx, `SELECT id FROM ms_stock_locations WHERE id=? AND division_id=? AND outlet_id=?
  AND active=1 AND (?<>'EXPIRED' OR kind='QUARANTINE') FOR UPDATE`, r.Location, r.Division, r.Outlet, r.ReasonCode)
	if err != nil {
		return err
	}
	if len(locations) != 1 {
		return ErrPurchaseUnavailable
	}
	orders, err := db.Select[int64](ctx, `SELECT p.id FROM tr_purchase_orders p JOIN tr_goods_receipts g ON g.po_id=p.id
  JOIN tr_goods_receipt_lines l ON l.receipt_id=g.id WHERE p.division_id=? AND p.outlet_id=? AND l.id=? FOR UPDATE`, r.Division, r.Outlet, r.Items[0].Item)
	if err != nil {
		return err
	}
	if len(orders) != 1 {
		return ErrPurchaseUnavailable
	}
	result, err := db.Exec(ctx, `INSERT INTO tr_refunds(refund_kind,purchase_order_id,source_location_id,requested_at,return_reason_code,reason,created_by,status,external_reference)
  VALUES ('PURCHASE',?,?,CURRENT_TIMESTAMP(6),NULLIF(?,''),?,?,'REQUESTED',?)`, orders[0], r.Location, r.ReasonCode, r.Reason, r.User, r.Number)
	if err != nil {
		return err
	}
	request, err := result.LastInsertId()
	if err != nil {
		return err
	}
	for _, item := range r.Items {
		amounts, err := db.Select[string](ctx, `SELECT CAST(ROUND(l.unit_cost*CAST(? AS DECIMAL(18,4)),2) AS CHAR)
  FROM tr_goods_receipt_lines l JOIN tr_goods_receipts g ON g.id=l.receipt_id WHERE l.id=? AND g.po_id=? AND (`+supplierReturnRemaining+`)>=CAST(? AS DECIMAL(18,4))
  AND ROUND(l.unit_cost*CAST(? AS DECIMAL(18,4)),2)>0`, item.Quantity, item.Item, orders[0], item.Quantity, item.Quantity)
		if err != nil {
			return err
		}
		if len(amounts) != 1 {
			return ErrPurchaseUnavailable
		}
		_, err = db.Exec(ctx, `INSERT INTO tr_refund_lines(refund_id,goods_receipt_line_id,quantity,amount) VALUES (?,?,?,?)`, request, item.Item, item.Quantity, amounts[0])
		if err != nil {
			return err
		}
	}
	return nil
}

type ReturnTask struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	ReasonCode string `db:"reason_code" json:"reasonCode"`
}

func (TransactionsDB) ReturnTasks(ctx context.Context, division int64, outlets []int64, supplier bool) ([]ReturnTask, error) {
	if len(outlets) == 0 {
		return []ReturnTask{}, nil
	}
	args := []any{division}
	for _, outlet := range outlets {
		args = append(args, outlet)
	}
	source := " JOIN tr_sales_orders p ON p.id=f.order_id"
	if supplier {
		source = " JOIN tr_purchase_orders p ON p.id=f.purchase_order_id"
	}
	return db.Select[ReturnTask](ctx, `SELECT f.id,COALESCE(f.external_reference,CONCAT('Retur #',f.id)) AS name,f.status,COALESCE(f.return_reason_code,'') AS reason_code
 FROM tr_refunds f`+source+` WHERE p.division_id=? AND p.outlet_id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(outlets)), ",")+`)
 AND f.status IN ('REQUESTED','APPROVED','SHIPPED','DESTROYED') ORDER BY f.id DESC`, args...)
}

type ReturnAction struct {
	Division, Outlet, ID, Shift          int64
	Supplier                             bool
	Restock                              bool
	Action, Evidence, Settlement, Method string
}

func (a ReturnAction) Post(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if a.Action == "complete" {
			registers, err := db.Select[int64](ctx, `SELECT r.id FROM ms_cash_registers r WHERE r.active=1 AND r.division_id=? AND r.outlet_id=?
    AND r.id=(SELECT s.cash_register_id FROM tr_cashier_shifts s WHERE s.id=?) FOR UPDATE`, a.Division, a.Outlet, a.Shift)
			if err != nil {
				return err
			}
			if len(registers) != 1 {
				return ErrPurchaseUnavailable
			}
			shifts, err := db.Select[int64](ctx, `SELECT id FROM tr_cashier_shifts WHERE id=? AND cash_register_id=? AND status='OPEN' FOR UPDATE`, a.Shift, registers[0])
			if err != nil {
				return err
			}
			if len(shifts) != 1 {
				return ErrPurchaseUnavailable
			}
		}
		source := " JOIN tr_sales_orders p ON p.id=f.order_id"
		if a.Supplier {
			source = " JOIN tr_purchase_orders p ON p.id=f.purchase_order_id"
		}
		type record struct {
			Status     string
			LocationID *int64
			OriginID   int64
			ReasonCode string
		}
		rows, err := db.Select[record](ctx, `SELECT f.status,f.source_location_id AS location_id,p.id AS origin_id,COALESCE(f.return_reason_code,'') AS reason_code FROM tr_refunds f`+source+
			` WHERE f.id=? AND p.division_id=? AND p.outlet_id=? FOR UPDATE`, a.ID, a.Division, a.Outlet)
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return ErrPurchaseUnavailable
		}
		row := rows[0]
		switch a.Action {
		case "approve", "reject":
			if row.Status != "REQUESTED" {
				return ErrPurchaseUnavailable
			}
			status := "APPROVED"
			if a.Action == "reject" {
				status = "REJECTED"
			}
			_, err = db.Exec(ctx, "UPDATE tr_refunds SET status=? WHERE id=?", status, a.ID)
			return err
		case "complete":
			if a.Supplier || row.Status != "APPROVED" {
				return ErrPurchaseUnavailable
			}
			payments, err := db.Select[int64](ctx, `SELECT p.id FROM tr_payments p WHERE p.order_id=? AND p.method_code=?
    AND p.amount-COALESCE((SELECT SUM(l.amount) FROM tr_refunds f JOIN tr_refund_lines l ON l.refund_id=f.id
     WHERE f.payment_id=p.id AND f.status='COMPLETED'),0)>=(SELECT SUM(amount) FROM tr_refund_lines WHERE refund_id=?)
    ORDER BY p.id LIMIT 1 FOR UPDATE`, row.OriginID, a.Method, a.ID)
			if err != nil {
				return err
			}
			if len(payments) != 1 {
				return ErrPurchaseUnavailable
			}
			if a.Restock {
				if err := a.restoreRetailStock(ctx); err != nil {
					return err
				}
			}
			_, err = db.Exec(ctx, `UPDATE tr_refunds SET status='COMPLETED',method_code=?,payment_id=?,cashier_shift_id=?,evidence_reference=NULLIF(?,''),settled_at=CURRENT_TIMESTAMP(6) WHERE id=?`, a.Method, payments[0], a.Shift, a.Evidence, a.ID)
			return err
		case "ship", "destroy":
			if !a.Supplier || row.Status != "APPROVED" || row.LocationID == nil || (a.Action == "destroy" && row.ReasonCode != "EXPIRED") {
				return ErrPurchaseUnavailable
			}
			locations, err := db.Select[int64](ctx, `SELECT id FROM ms_stock_locations WHERE id=? AND active=1 AND division_id=? AND outlet_id=? FOR UPDATE`, *row.LocationID, a.Division, a.Outlet)
			if err != nil {
				return err
			}
			if len(locations) != 1 {
				return ErrPurchaseUnavailable
			}
			short, err := db.Select[int64](ctx, `SELECT pl.stock_item_id FROM tr_refund_lines l
    JOIN tr_goods_receipt_lines d ON d.id=l.goods_receipt_line_id JOIN tr_purchase_order_lines pl ON pl.id=d.po_line_id
    WHERE l.refund_id=? GROUP BY pl.stock_item_id HAVING SUM(l.quantity)>
     COALESCE((SELECT SUM(m.quantity_delta) FROM tr_stock_movements m WHERE m.location_id=? AND m.stock_item_id=pl.stock_item_id),0)`, a.ID, *row.LocationID)
			if err != nil {
				return err
			}
			if len(short) != 0 {
				return ErrPurchaseUnavailable
			}
			cause, status, disposition := "PURCHASE_RETURN", "SHIPPED", "RETURN_SUPPLIER"
			if a.Action == "destroy" {
				cause, status, disposition = "EXPIRED_DESTROY", "DESTROYED", "DESTROY"
			}
			_, err = db.Exec(ctx, `INSERT INTO tr_stock_movements(outlet_id,location_id,stock_item_id,occurred_at,source_type,source_line_id,quantity_delta,unit_cost)
    SELECT ?,?,pl.stock_item_id,CURRENT_TIMESTAMP(6),?,l.id,-l.quantity,d.unit_cost FROM tr_refund_lines l
    JOIN tr_goods_receipt_lines d ON d.id=l.goods_receipt_line_id JOIN tr_purchase_order_lines pl ON pl.id=d.po_line_id
    WHERE l.refund_id=?`, a.Outlet, *row.LocationID, cause, a.ID)
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `UPDATE tr_refunds SET status=?,disposition_type=?,evidence_reference=?,
    shipped_at=IF(?='SHIPPED',CURRENT_TIMESTAMP(6),NULL),destroyed_at=IF(?='DESTROYED',CURRENT_TIMESTAMP(6),NULL) WHERE id=?`, status, disposition, a.Evidence, status, status, a.ID)
			return err
		case "settle":
			if !a.Supplier || (row.Status != "SHIPPED" && row.Status != "DESTROYED") {
				return ErrPurchaseUnavailable
			}
			_, err = db.Exec(ctx, `UPDATE tr_refunds SET status='SETTLED',settlement_type=?,settled_at=CURRENT_TIMESTAMP(6) WHERE id=?`, a.Settlement, a.ID)
			return err
		}
		return ErrPurchaseUnavailable
	})
}

func (a ReturnAction) restoreRetailStock(ctx context.Context) error {
	type source struct {
		Location int64
		Line     int64
	}
	rows, err := db.Select[source](ctx, `SELECT m.location_id AS location,d.id AS line FROM tr_refund_lines d
  JOIN tr_sales_order_lines l ON l.id=d.sales_line_id JOIN ms_item_variants v ON v.id=l.variant_id
  JOIN ms_items i ON i.id=v.item_id JOIN tr_stock_movements m ON m.source_type='SALE' AND m.source_line_id=l.id
  JOIN ms_stock_locations x ON x.id=m.location_id
  WHERE d.refund_id=? AND i.kind='RETAIL' AND m.quantity_delta<0 AND x.division_id=? AND x.outlet_id=?
  AND x.active=1 AND x.kind<>'QUARANTINE' ORDER BY x.id,d.id FOR UPDATE`, a.ID, a.Division, a.Outlet)
	if err != nil {
		return err
	}
	counts, err := db.Select[int64](ctx, "SELECT COUNT(*) FROM tr_refund_lines WHERE refund_id=?", a.ID)
	if err != nil {
		return err
	}
	// A line consumes several stock items when modifiers are linked to stock, so its
	// movements repeat the line; every one of them must come from the same location.
	locations := map[int64]int64{}
	lines := []int64{}
	for _, row := range rows {
		location, seen := locations[row.Line]
		if seen && location != row.Location {
			return ErrPurchaseUnavailable
		}
		if !seen {
			locations[row.Line] = row.Location
			lines = append(lines, row.Line)
		}
	}
	if len(lines) == 0 || int64(len(lines)) != counts[0] {
		return ErrPurchaseUnavailable
	}
	prior := `COALESCE((SELECT SUM(p.quantity) FROM tr_refund_lines p JOIN tr_refunds f ON f.id=p.refund_id
   WHERE p.sales_line_id=l.id AND p.restock=1 AND f.status='COMPLETED'),0)`
	delta := `ROUND(-m.quantity_delta*(d.quantity+` + prior + `)/l.quantity,6)-ROUND(-m.quantity_delta*` + prior + `/l.quantity,6)`
	for _, line := range lines {
		_, err = db.Exec(ctx, `INSERT INTO tr_stock_movements(outlet_id,location_id,stock_item_id,occurred_at,source_type,source_line_id,quantity_delta,unit_cost)
  SELECT m.outlet_id,m.location_id,m.stock_item_id,CURRENT_TIMESTAMP(6),'REFUND',d.id,`+delta+`,m.unit_cost
  FROM tr_refund_lines d JOIN tr_sales_order_lines l ON l.id=d.sales_line_id
  JOIN tr_stock_movements m ON m.source_type='SALE' AND m.source_line_id=l.id WHERE d.id=? AND (`+delta+`)>0`, line)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `UPDATE tr_refund_lines SET restock=1 WHERE id=?`, line)
		if err != nil {
			return err
		}
	}
	return nil
}
