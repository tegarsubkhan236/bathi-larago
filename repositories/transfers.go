package repositories

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
)

var ErrTransferItemUnmatched = errors.New("no item with the same code and unit at the destination outlet")

const transferRemaining = `l.sent_qty-COALESCE((SELECT SUM(d.received_qty) FROM tr_stock_transfer_receipt_lines d WHERE d.transfer_line_id=l.id),0)`

func (TransactionsDB) TransferChoices(ctx context.Context, division int64, outlets []int64) ([]ReceiptChoice, error) {
	if len(outlets) == 0 {
		return []ReceiptChoice{}, nil
	}
	args := []any{division}
	for _, id := range outlets {
		args = append(args, id)
	}
	return db.Select[ReceiptChoice](ctx, `SELECT l.id,t.id AS document_id,x.outlet_id,CONCAT(t.transfer_no,' / ',i.name,' / ',x.name) AS name,
 CAST(`+transferRemaining+` AS CHAR) AS remaining,`+stockPickerFields+`
 FROM tr_stock_transfer_lines l JOIN tr_stock_transfers t ON t.id=l.transfer_id
 JOIN ms_stock_items i ON i.id=l.stock_item_id JOIN ms_stock_locations x ON x.id=t.to_location_id
 WHERE t.division_id=? AND x.active=1 AND x.outlet_id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(outlets)), ",")+`)
 AND t.status IN ('SENT','PARTIAL') HAVING remaining+0>0 ORDER BY t.id DESC,l.id`, args...)
}

func (TransactionsDB) SendTransfer(ctx context.Context, division, from, to int64, number string, items []DocumentItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		type location struct {
			ID     int64
			Outlet int64 `db:"outlet_id"`
		}
		locations, err := db.Select[location](ctx, `SELECT id,outlet_id FROM ms_stock_locations WHERE division_id=? AND active=1 AND id IN (?,?) ORDER BY id FOR UPDATE`, division, from, to)
		if err != nil {
			return err
		}
		if len(locations) != 2 {
			return ErrStockLocationUnavailable
		}
		outlets := map[int64]int64{}
		for _, l := range locations {
			outlets[l.ID] = l.Outlet
		}
		result, err := db.Exec(ctx, `INSERT INTO tr_stock_transfers(transfer_no,division_id,from_location_id,to_location_id,requested_at,sent_at,status)
   VALUES (?,?,?,?,CURRENT_TIMESTAMP(6),CURRENT_TIMESTAMP(6),'SENT')`, number, division, from, to)
		if err != nil {
			return err
		}
		transfer, err := result.LastInsertId()
		if err != nil {
			return err
		}
		for _, item := range items {
			stock, err := db.Select[int64](ctx, `SELECT stock_item_id FROM tr_stock_movements WHERE location_id=? AND stock_item_id=?
   GROUP BY stock_item_id HAVING SUM(quantity_delta)>=CAST(? AS DECIMAL(18,6))`, from, item.Item, item.Quantity)
			if err != nil {
				return err
			}
			if len(stock) != 1 {
				return ErrStockLocationUnavailable
			}
			destination, err := db.Select[int64](ctx, `SELECT d.id FROM ms_stock_items s JOIN ms_stock_items d ON d.code=s.code AND d.base_unit_code=s.base_unit_code AND d.outlet_id=? AND d.active=1
   WHERE s.id=? AND s.outlet_id=?`, outlets[to], item.Item, outlets[from])
			if err != nil {
				return err
			}
			if len(destination) != 1 {
				return ErrTransferItemUnmatched
			}
			result, err := db.Exec(ctx, `INSERT INTO tr_stock_transfer_lines(transfer_id,stock_item_id,to_stock_item_id,requested_qty,sent_qty) VALUES (?,?,?,?,?)`, transfer, item.Item, destination[0], item.Quantity, item.Quantity)
			if err != nil {
				return err
			}
			line, err := result.LastInsertId()
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `INSERT INTO tr_stock_movements(outlet_id,location_id,stock_item_id,occurred_at,source_type,source_line_id,quantity_delta)
   VALUES (?,?,?,CURRENT_TIMESTAMP(6),'TRANSFER_SEND',?,-CAST(? AS DECIMAL(18,6)))`, outlets[from], from, item.Item, line, item.Quantity)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (TransactionsDB) ReceiveTransfer(ctx context.Context, division, destination int64, number string, items []DocumentItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locations, err := db.Select[int64](ctx, `SELECT outlet_id FROM ms_stock_locations WHERE id=? AND division_id=? AND active=1 FOR UPDATE`, destination, division)
		if err != nil {
			return err
		}
		if len(locations) != 1 {
			return ErrStockLocationUnavailable
		}
		outlet := locations[0]
		transfers, err := db.Select[int64](ctx, `SELECT t.id FROM tr_stock_transfers t JOIN tr_stock_transfer_lines l ON l.transfer_id=t.id
   WHERE l.id=? AND t.division_id=? AND t.to_location_id=? AND t.status IN ('SENT','PARTIAL') FOR UPDATE`, items[0].Item, division, destination)
		if err != nil {
			return err
		}
		if len(transfers) != 1 {
			return ErrStockLocationUnavailable
		}
		result, err := db.Exec(ctx, `INSERT INTO tr_stock_transfer_receipts(transfer_id,receipt_no,received_at)
   VALUES (?,?,CURRENT_TIMESTAMP(6))`, transfers[0], number)
		if err != nil {
			return err
		}
		receipt, err := result.LastInsertId()
		if err != nil {
			return err
		}
		for _, item := range items {
			eligible, err := db.Select[int64](ctx, `SELECT l.id FROM tr_stock_transfer_lines l WHERE l.id=? AND l.transfer_id=? AND (`+transferRemaining+`)>=CAST(? AS DECIMAL(18,6))`, item.Item, transfers[0], item.Quantity)
			if err != nil {
				return err
			}
			if len(eligible) != 1 {
				return ErrStockLocationUnavailable
			}
			result, err := db.Exec(ctx, `INSERT INTO tr_stock_transfer_receipt_lines(receipt_id,transfer_line_id,received_qty) VALUES (?,?,?)`, receipt, item.Item, item.Quantity)
			if err != nil {
				return err
			}
			detail, err := result.LastInsertId()
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `INSERT INTO tr_stock_movements(outlet_id,location_id,stock_item_id,occurred_at,source_type,source_line_id,quantity_delta)
   SELECT ?,?,l.to_stock_item_id,CURRENT_TIMESTAMP(6),'TRANSFER_RECEIPT',?,? FROM tr_stock_transfer_lines l WHERE l.id=?`, outlet, destination, detail, item.Quantity, item.Item)
			if err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `UPDATE tr_stock_transfers SET status=IF(EXISTS(SELECT 1 FROM tr_stock_transfer_lines l
   WHERE l.transfer_id=? AND (`+transferRemaining+`)>0),'PARTIAL','RECEIVED') WHERE id=?`, transfers[0], transfers[0])
		return err
	})
}
