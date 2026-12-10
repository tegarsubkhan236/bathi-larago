package repositories

import (
	"context"

	"go.laravel.com/db"
)

func (MasterDB) OutletContains(ctx context.Context, table string, id, outletID int64) (bool, error) {
	clause, values := masterOutletScope(table, outletID)
	count, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM "+table+" WHERE id=? AND "+clause, append([]any{id}, values...)...)
	return count > 0, err
}

func masterOutletScope(table string, outletID int64) (string, []any) {
	args := []any{outletID}
	switch table {
	case "ms_suppliers", "ms_categories", "ms_items", "ms_item_variants", "ms_stock_items",
		"ms_stock_locations", "ms_cash_registers", "ms_variant_prices":
		return table + ".outlet_id=?", args
	}
	return "1=0", nil
}
