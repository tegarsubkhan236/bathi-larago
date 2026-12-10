package migrations

import (
	"context"

	"go.laravel.com/db"
)

func seedDivisionCatalog(ctx context.Context) error {
	for _, division := range []struct{ code, name, kind, oldName string }{
		{"FNB", "F&B", "food_beverage", "Demo F&B"},
		{"MINIMARKET", "Minimarket", "retail", "Demo Retail"},
		{"VAPESTORE", "Vapestore", "retail", ""},
	} {
		if division.oldName != "" {
			if _, err := db.Exec(ctx, "UPDATE ms_divisions SET code=?, name=?, kind=? WHERE code IS NULL AND name=?", division.code, division.name, division.kind, division.oldName); err != nil {
				return err
			}
		}
		if _, err := db.Exec(ctx, "INSERT INTO ms_divisions (code, name, kind, is_active, created_at, updated_at) VALUES (?, ?, ?, TRUE, CURRENT_TIMESTAMP(6), CURRENT_TIMESTAMP(6)) ON DUPLICATE KEY UPDATE name=VALUES(name), kind=VALUES(kind), is_active=TRUE, updated_at=CURRENT_TIMESTAMP(6)", division.code, division.name, division.kind); err != nil {
			return err
		}
	}
	return nil
}
