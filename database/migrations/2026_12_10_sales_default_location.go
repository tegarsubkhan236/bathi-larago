package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Each outlet sells from one default stock location, so cashiers never pick one at checkout.
// The generated column lets a unique index allow at most one default per outlet.
func addSalesDefaultLocation(ctx context.Context) error {
	if _, err := db.Exec(ctx, `ALTER TABLE ms_stock_locations
 ADD COLUMN is_sales_default BOOLEAN NOT NULL DEFAULT FALSE,
 ADD COLUMN sales_default_outlet_id BIGINT UNSIGNED AS (IF(is_sales_default, outlet_id, NULL)) VIRTUAL,
 ADD UNIQUE KEY uq_stock_location_sales_default (sales_default_outlet_id),
 ADD CONSTRAINT chk_stock_location_sales_default CHECK (NOT is_sales_default OR kind <> 'QUARANTINE')`); err != nil {
		return err
	}
	// Backfill: the location an outlet last sold from, else its first sellable location (shop floor, then kitchen, then storage).
	defaults, err := db.Select[int64](ctx, `SELECT COALESCE(
   (SELECT m.location_id FROM tr_stock_movements m JOIN ms_stock_locations s ON s.id=m.location_id
     WHERE m.outlet_id=o.outlet_id AND m.source_type='SALE' AND s.active=1 AND s.kind<>'QUARANTINE'
     ORDER BY m.occurred_at DESC, m.id DESC LIMIT 1),
   (SELECT s.id FROM ms_stock_locations s WHERE s.outlet_id=o.outlet_id AND s.active=1 AND s.kind<>'QUARANTINE'
     ORDER BY FIELD(s.kind,'RETAIL','KITCHEN','STORAGE'), s.id LIMIT 1), 0)
  FROM (SELECT DISTINCT outlet_id FROM ms_stock_locations) o`)
	if err != nil {
		return err
	}
	for _, location := range defaults {
		if location == 0 {
			continue
		}
		if _, err := db.Exec(ctx, "UPDATE ms_stock_locations SET is_sales_default=TRUE WHERE id=?", location); err != nil {
			return err
		}
	}
	return nil
}
