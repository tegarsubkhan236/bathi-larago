package repositories

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
)

var ErrPurchaseUnavailable = errors.New("purchase data or remaining quantity unavailable")

type ReceiptChoice struct {
	DocumentID int64  `db:"document_id" json:"documentId"`
	ID         int64  `json:"id"`
	OutletID   int64  `db:"outlet_id" json:"outletId"`
	Name       string `json:"name"`
	Remaining  string `json:"remaining"`
	Code       string `json:"code,omitempty"`
	Barcode    string `json:"barcode,omitempty"`
	Category   string `json:"category,omitempty"`
}

const receiptRemaining = `ROUND(l.ordered_qty*l.base_qty_per_unit,6)-COALESCE((SELECT SUM(d.accepted_base_qty) FROM tr_goods_receipt_lines d WHERE d.po_line_id=l.id),0)`

func (TransactionsDB) ReceiptChoices(ctx context.Context, division int64, outlets []int64) ([]ReceiptChoice, error) {
	if len(outlets) == 0 {
		return []ReceiptChoice{}, nil
	}
	args := []any{division}
	for _, id := range outlets {
		args = append(args, id)
	}
	return db.Select[ReceiptChoice](ctx, `SELECT l.id,p.id AS document_id,p.outlet_id,CONCAT(p.po_number,' / ',i.name,' (',i.base_unit_code,')') AS name,
 CAST(`+receiptRemaining+` AS CHAR) AS remaining,`+stockPickerFields+` FROM tr_purchase_order_lines l
 JOIN tr_purchase_orders p ON p.id=l.po_id JOIN ms_stock_items i ON i.id=l.stock_item_id
 WHERE p.division_id=? AND p.outlet_id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(outlets)), ",")+`)
 AND p.status IN ('ORDERED','PARTIAL') HAVING remaining+0>0 ORDER BY p.id DESC,l.line_no`, args...)
}

type DocumentItem struct {
	Item     int64  `json:"item"`
	Quantity string `json:"quantity"`
	Cost     string `json:"cost"`
}

func (TransactionsDB) CreatePurchase(ctx context.Context, division, outlet, user, supplier int64, number string, items []DocumentItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		rows, err := db.Select[int64](ctx, `SELECT s.id FROM ms_suppliers s JOIN ms_outlets o ON o.id=? AND o.business_id=? AND o.is_active=1 WHERE s.id=? AND s.outlet_id=o.id AND s.active=1`, outlet, division, supplier)
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return ErrPurchaseUnavailable
		}
		result, err := db.Exec(ctx, `INSERT INTO tr_purchase_orders(outlet_id,division_id,supplier_id,po_number,ordered_at,created_by,status)
   VALUES (?,?,?,?,CURRENT_TIMESTAMP(6),?,'ORDERED')`, outlet, division, supplier, number, user)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		for index, item := range items {
			line, err := db.Exec(ctx, `INSERT INTO tr_purchase_order_lines(po_id,line_no,stock_item_id,ordered_qty,purchase_unit_code,base_qty_per_unit,unit_cost)
    SELECT ?,?,id,?,base_unit_code,1,? FROM ms_stock_items WHERE id=? AND outlet_id=? AND active=1`, id, index+1, item.Quantity, item.Cost, item.Item, outlet)
			if err != nil {
				return err
			}
			count, err := line.RowsAffected()
			if err != nil {
				return err
			}
			if count != 1 {
				return ErrPurchaseUnavailable
			}
		}
		return nil
	})
}
func (TransactionsDB) ReceivePurchase(ctx context.Context, division, outlet, user, location int64, number string, items []DocumentItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locations, err := db.Select[int64](ctx, `SELECT id FROM ms_stock_locations WHERE id=? AND outlet_id=? AND division_id=? AND active=1 FOR UPDATE`, location, outlet, division)
		if err != nil {
			return err
		}
		if len(locations) != 1 {
			return ErrPurchaseUnavailable
		}
		orders, err := db.Select[int64](ctx, `SELECT p.id FROM tr_purchase_orders p JOIN tr_purchase_order_lines l ON l.po_id=p.id
   WHERE l.id=? AND p.division_id=? AND p.outlet_id=? AND p.status IN ('ORDERED','PARTIAL') FOR UPDATE`, items[0].Item, division, outlet)
		if err != nil {
			return err
		}
		if len(orders) != 1 {
			return ErrPurchaseUnavailable
		}
		result, err := db.Exec(ctx, `INSERT INTO tr_goods_receipts(po_id,location_id,receipt_no,received_at,received_by)
   VALUES (?,?,?,CURRENT_TIMESTAMP(6),?)`, orders[0], location, number, user)
		if err != nil {
			return err
		}
		receipt, err := result.LastInsertId()
		if err != nil {
			return err
		}
		for _, item := range items {
			eligible, err := db.Select[int64](ctx, `SELECT l.id FROM tr_purchase_order_lines l WHERE l.id=? AND l.po_id=? AND (`+receiptRemaining+`)>=CAST(? AS DECIMAL(18,6))`, item.Item, orders[0], item.Quantity)
			if err != nil {
				return err
			}
			if len(eligible) != 1 {
				return ErrPurchaseUnavailable
			}
			result, err := db.Exec(ctx, `INSERT INTO tr_goods_receipt_lines(receipt_id,po_line_id,accepted_base_qty,unit_cost)
   SELECT ?,l.id,?,ROUND(l.unit_cost/l.base_qty_per_unit,2) FROM tr_purchase_order_lines l WHERE l.id=?`, receipt, item.Quantity, item.Item)
			if err != nil {
				return err
			}
			detail, err := result.LastInsertId()
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `INSERT INTO tr_stock_movements(outlet_id,location_id,stock_item_id,occurred_at,source_type,source_line_id,quantity_delta,unit_cost)
   SELECT ?,?,l.stock_item_id,CURRENT_TIMESTAMP(6),'PO_RECEIPT',d.id,d.accepted_base_qty,d.unit_cost
   FROM tr_goods_receipt_lines d JOIN tr_purchase_order_lines l ON l.id=d.po_line_id WHERE d.id=?`, outlet, location, detail)
			if err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `UPDATE tr_purchase_orders SET status=IF(EXISTS(SELECT 1 FROM tr_purchase_order_lines l
   WHERE l.po_id=? AND (`+receiptRemaining+`)>0),'PARTIAL','RECEIVED') WHERE id=?`, orders[0], orders[0])
		return err
	})
}
