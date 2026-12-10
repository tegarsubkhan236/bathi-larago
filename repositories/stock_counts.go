package repositories

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
)

var ErrStockLocationUnavailable = errors.New("stock location or item unavailable")

type StockChoice struct {
	OutletID int64  `db:"outlet_id" json:"outletId,omitempty"`
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Code     string `json:"code,omitempty"`
	Category string `json:"category,omitempty"`
	Barcode  string `json:"barcode,omitempty"`
}

// A retail variant identifies a stock item for scanning only when one sale consumes one unit of that item alone.
const directStockVariants = ` FROM ms_variant_components c JOIN ms_item_variants v ON v.id=c.variant_id
	LEFT JOIN ms_items product ON product.id=v.item_id LEFT JOIN ms_categories cat ON cat.id=product.category_id
	WHERE c.stock_item_id=i.id AND c.qty_per_sale=1
	AND NOT EXISTS (SELECT 1 FROM ms_variant_components other WHERE other.variant_id=v.id AND other.stock_item_id<>i.id)`

const stockPickerFields = `i.code,
	COALESCE((SELECT CASE WHEN COUNT(DISTINCT v.barcode)=1 THEN MIN(v.barcode) END` + directStockVariants + `),'') AS barcode,
	COALESCE((SELECT CASE WHEN COUNT(DISTINCT cat.id)=1 THEN MIN(cat.name) END` + directStockVariants + `),'') AS category`

func (TransactionsDB) StockChoices(ctx context.Context, division int64, outlets []int64) ([]StockChoice, []StockChoice, error) {
	locations := []StockChoice{}
	items := []StockChoice{}
	if len(outlets) == 0 {
		return locations, items, nil
	}
	args := []any{division}
	for _, outlet := range outlets {
		args = append(args, outlet)
	}
	scope := "x.division_id=? AND x.active=1 AND x.outlet_id IN (" + strings.TrimSuffix(strings.Repeat("?,", len(outlets)), ",") + ")"
	locations, err := db.Select[StockChoice](ctx, "SELECT x.id,x.outlet_id,CONCAT(o.name,' / ',x.name) AS name FROM ms_stock_locations x JOIN ms_outlets o ON o.id=x.outlet_id WHERE "+scope+" ORDER BY name,x.id", args...)
	if err != nil {
		return nil, nil, err
	}
	items, err = db.Select[StockChoice](ctx, "SELECT DISTINCT i.id,i.outlet_id,CONCAT(i.name,' (',i.base_unit_code,')') AS name,"+stockPickerFields+" FROM ms_stock_items i JOIN tr_stock_movements m ON m.stock_item_id=i.id JOIN ms_stock_locations x ON x.id=m.location_id WHERE "+scope+" ORDER BY name,i.id", args...)
	return locations, items, err
}

func (TransactionsDB) PostStockCount(ctx context.Context, division, outlet, location, user int64, note string, counted []DocumentItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids, err := db.Select[int64](ctx, "SELECT id FROM ms_stock_locations WHERE id=? AND division_id=? AND outlet_id=? AND active=1 FOR UPDATE", location, division, outlet)
		if err != nil {
			return err
		}
		if len(ids) != 1 {
			return ErrStockLocationUnavailable
		}
		result, err := db.Exec(ctx, `INSERT INTO tr_stock_adjustments(location_id,adjusted_at,reason,note,created_by,status)
   VALUES (?,CURRENT_TIMESTAMP(6),'STOCK_COUNT',NULLIF(?,''),?,'POSTED')`, location, note, user)
		if err != nil {
			return err
		}
		adjustment, err := result.LastInsertId()
		if err != nil {
			return err
		}
		for _, item := range counted {
			items, err := db.Select[int64](ctx, `SELECT DISTINCT m.stock_item_id FROM tr_stock_movements m
   JOIN ms_stock_locations x ON x.id=m.location_id WHERE x.division_id=? AND x.outlet_id=? AND m.stock_item_id=?`, division, outlet, item.Item)
			if err != nil {
				return err
			}
			if len(items) != 1 {
				return ErrStockLocationUnavailable
			}
			result, err := db.Exec(ctx, `INSERT INTO tr_stock_adjustment_lines(adjustment_id,stock_item_id,recorded_qty,actual_qty)
   SELECT ?,?,COALESCE(SUM(quantity_delta),0),? FROM tr_stock_movements WHERE location_id=? AND stock_item_id=?`, adjustment, item.Item, item.Quantity, location, item.Item)
			if err != nil {
				return err
			}
			line, err := result.LastInsertId()
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `INSERT INTO tr_stock_movements(outlet_id,location_id,stock_item_id,occurred_at,source_type,source_line_id,quantity_delta)
   SELECT ?,?,stock_item_id,CURRENT_TIMESTAMP(6),'ADJUSTMENT',id,actual_qty-recorded_qty
   FROM tr_stock_adjustment_lines WHERE id=? AND actual_qty<>recorded_qty`, outlet, location, line)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
