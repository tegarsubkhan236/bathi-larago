package repositories

import (
	"context"

	"go.laravel.com/db"
)

// StockReportFilter scopes balance rows to authorized outlets.
type StockReportFilter struct {
	DivisionID int64
	OutletIDs  []int64
	LocationID int64
	ByOutlet   bool
	Offset     int64
}

// StockReportLocations includes historical locations that can still hold stock.
func (TransactionsDB) StockReportLocations(ctx context.Context, divisionID int64, outletIDs []int64) ([]StockChoice, error) {
	if len(outletIDs) == 0 {
		return []StockChoice{}, nil
	}
	return db.Select[StockChoice](ctx, `SELECT x.id, x.outlet_id, CONCAT(o.name, ' / ', x.name) AS name
		FROM ms_stock_locations x JOIN ms_outlets o ON o.id=x.outlet_id
		WHERE x.division_id=? AND x.outlet_id IN (?) ORDER BY o.name, x.name, x.id`, divisionID, db.In(outletIDs))
}

// StockBalances returns balances by location or totals by outlet and item.
func (TransactionsDB) StockBalances(ctx context.Context, filter StockReportFilter) ([]Operation, error) {
	if len(filter.OutletIDs) == 0 {
		return []Operation{}, nil
	}
	const source = ` FROM v_tr_stock_on_hand v
		JOIN ms_stock_locations x ON x.id=v.location_id
		JOIN ms_outlets o ON o.id=x.outlet_id
		JOIN ms_stock_items i ON i.id=v.stock_item_id
		WHERE x.division_id=? AND x.outlet_id IN (?)`
	args := []any{filter.DivisionID, db.In(filter.OutletIDs)}
	if filter.ByOutlet {
		return db.Select[Operation](ctx, `SELECT i.name AS reference, o.name AS subject,
			CONCAT(SUM(v.quantity_on_hand) + 0, ' ', i.base_unit_code) AS detail, '' AS status`+source+
			` GROUP BY o.id, o.name, i.id, i.name, i.base_unit_code
			ORDER BY o.name, o.id, i.name, i.id LIMIT 26 OFFSET ?`, append(args, filter.Offset)...)
	}
	location := ""
	if filter.LocationID != 0 {
		location = " AND x.id=?"
		args = append(args, filter.LocationID)
	}
	return db.Select[Operation](ctx, `SELECT i.name AS reference, CONCAT(o.name, ' / ', x.name) AS subject,
		CONCAT(v.quantity_on_hand + 0, ' ', i.base_unit_code) AS detail, '' AS status`+source+location+
		` ORDER BY o.name, o.id, x.name, x.id, i.name, i.id LIMIT 26 OFFSET ?`, append(args, filter.Offset)...)
}

// StockMovements lists inventory changes within the selected stock locations.
func (TransactionsDB) StockMovements(ctx context.Context, filter StockReportFilter) ([]Operation, error) {
	if len(filter.OutletIDs) == 0 {
		return []Operation{}, nil
	}
	location := ""
	args := []any{filter.DivisionID, db.In(filter.OutletIDs)}
	if filter.LocationID != 0 {
		location = " AND x.id=?"
		args = append(args, filter.LocationID)
	}
	return db.Select[Operation](ctx, `SELECT i.name AS reference, CONCAT(o.name, ' / ', x.name) AS subject,
		CONCAT(m.quantity_delta + 0, ' ', i.base_unit_code, ' | ', DATE_FORMAT(m.occurred_at, '%d/%m/%Y %H:%i')) AS detail,
		m.source_type AS status
		FROM tr_stock_movements m JOIN ms_stock_locations x ON x.id=m.location_id
		JOIN ms_outlets o ON o.id=x.outlet_id JOIN ms_stock_items i ON i.id=m.stock_item_id
		WHERE x.division_id=? AND x.outlet_id IN (?)`+location+
		` ORDER BY m.occurred_at DESC, m.id DESC LIMIT 26 OFFSET ?`, append(args, filter.Offset)...)
}
