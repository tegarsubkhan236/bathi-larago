package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
)

var posGrants = map[string][]string{
	"admin":      {"catalog.manage", "price.manage", "customer.manage", "supplier.manage", "payment_method.manage", "promotion.manage", "tax.manage", "recipe.manage", "dining.manage", "cash_register.manage", "sale.create", "payment.capture", "refund.create", "refund.approve", "shift.manage", "stock.count", "stock.adjust", "purchase.manage", "receipt.manage", "transfer.manage", "kitchen.update", "report.view"},
	"cashier":    {"catalog.view", "sale.create", "payment.capture", "refund.create", "shift.manage"},
	"sales":      {"catalog.view", "sale.create", "payment.capture", "refund.create"},
	"service":    {"catalog.view", "order.manage", "dining.operate"},
	"kitchen":    {"kitchen.update"},
	"stock":      {"catalog.view", "stock.count", "purchase.manage", "receipt.manage", "transfer.manage"},
	"supervisor": {"catalog.view", "catalog.manage", "supplier.manage", "price.manage", "sale.create", "payment.capture", "refund.create", "refund.approve", "shift.manage", "stock.count", "stock.adjust", "purchase.manage", "receipt.manage", "transfer.manage", "kitchen.update", "report.view"},
}

func seedPOSPermissions(ctx context.Context) error {
	now := time.Now().UTC()
	ids := make(map[string]int64)
	for _, grants := range posGrants {
		for _, slug := range grants {
			if _, ok := ids[slug]; ok {
				continue
			}
			id, err := db.Table("cr_permissions").WhereEq("slug", slug).Value[int64](ctx, "id")
			if err != nil {
				id, err = db.Table("cr_permissions").InsertGetID(ctx, db.Values{"name": slug, "slug": slug, "created_at": now, "updated_at": now})
				if err != nil {
					return err
				}
			}
			ids[slug] = id
		}
	}
	for role, grants := range posGrants {
		roleID, err := db.Table("cr_roles").WhereEq("slug", role).Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		for _, slug := range grants {
			if _, err := db.Exec(ctx, "INSERT IGNORE INTO cr_role_permissions (role_id, permission_id, created_at, updated_at) VALUES (?, ?, ?, ?)", roleID, ids[slug], now, now); err != nil {
				return err
			}
		}
	}
	return nil
}
