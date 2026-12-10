package migrations

import (
	"context"

	"go.laravel.com/db"
)

// A modifier option may consume one stock item per portion sold, e.g. Extra shot = 18 g coffee.
func addModifierOptionStock(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE ms_modifier_options
 ADD COLUMN stock_item_id BIGINT UNSIGNED NULL,
 ADD COLUMN qty_per_sale DECIMAL(18,6) NULL,
 ADD CONSTRAINT chk_modifier_option_stock CHECK ((stock_item_id IS NULL AND qty_per_sale IS NULL) OR (stock_item_id IS NOT NULL AND qty_per_sale > 0)),
 ADD CONSTRAINT fk_modifier_option_stock_item FOREIGN KEY (stock_item_id) REFERENCES ms_stock_items(id)`)
	return err
}
