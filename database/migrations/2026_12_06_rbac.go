package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var roleNames = []string{"super_admin", "admin", "staff", "cashier", "service", "kitchen", "stock", "sales", "supervisor"}
var permissionNames = []string{"business.create", "admin.create", "admin.assign", "outlet.create", "staff.create", "role.manage", "permission.manage", "sale.process", "order.manage", "kitchen.update", "stock.manage", "catalog.view", "outlet.approve"}

func createRoles(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.String("slug").Unique()
		t.Boolean("is_system").Default(false)
		t.Boolean("is_active").Default(true)
		t.Timestamps()
	})
}
func createPermissions(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.String("slug").Unique()
		t.Timestamps()
	})
}
func createRolePermissions(ctx context.Context) error {
	return schema.Create(ctx, "role_permissions", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("role_id").Constrained().CascadeOnDelete()
		t.ForeignID("permission_id").Constrained().CascadeOnDelete()
		t.Timestamps()
		t.Unique("role_id", "permission_id")
	})
}
func addUserRole(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(t *schema.Blueprint) {
		t.ForeignID("role_id").Nullable().Constrained()
		t.Boolean("is_admin").Default(false)
	})
}
func createAdminOutlets(ctx context.Context) error {
	return schema.Create(ctx, "admin_outlets", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.ForeignID("business_id").Constrained().CascadeOnDelete()
		t.ForeignID("outlet_id").Constrained().CascadeOnDelete()
		t.Timestamps()
		t.Foreign("outlet_id", "business_id").References("outlets", "id", "business_id").CascadeOnDelete()
		t.Unique("user_id", "outlet_id")
	})
}
func backfillRoles(ctx context.Context) error {
	now := time.Now().UTC()
	roles := make(map[string]int64)
	for _, slug := range roleNames {
		id, err := db.Table("roles").InsertGetID(ctx, db.Values{"name": slug, "slug": slug, "is_system": true, "is_active": true, "created_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		roles[slug] = id
	}
	permissions := make(map[string]int64)
	for _, slug := range permissionNames {
		id, err := db.Table("permissions").InsertGetID(ctx, db.Values{"name": slug, "slug": slug, "created_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		permissions[slug] = id
	}
	grants := map[string][]string{
		"admin":      {"outlet.create", "staff.create"},
		"cashier":    {"sale.process", "catalog.view"},
		"service":    {"order.manage", "catalog.view"},
		"kitchen":    {"kitchen.update"},
		"stock":      {"stock.manage", "catalog.view"},
		"sales":      {"catalog.view", "sale.process"},
		"supervisor": {"order.manage", "stock.manage", "outlet.approve", "catalog.view"},
	}
	for role, names := range grants {
		for _, name := range names {
			if err := db.Table("role_permissions").Insert(ctx, db.Values{"role_id": roles[role], "permission_id": permissions[name], "created_at": now, "updated_at": now}); err != nil {
				return err
			}
		}
	}
	type oldUser struct {
		ID   int64
		Role string
	}
	users, err := db.Table("users").Select("id", "role").Get[oldUser](ctx)
	if err != nil {
		return err
	}
	for _, user := range users {
		slug := user.Role
		if slug == "staff" {
			kind, err := db.Table("staff_assignments").WhereEq("user_id", user.ID).Value[string](ctx, "kind")
			if err == nil {
				slug = kind
			}
		}
		id, ok := roles[slug]
		if !ok {
			id = roles["staff"]
		}
		isAdmin := slug == "admin" || slug == "super_admin"
		if _, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{"role_id": id, "is_admin": isAdmin}); err != nil {
			return err
		}
		if slug == "admin" {
			businesses, err := db.Table("admin_businesses").WhereEq("user_id", user.ID).Pluck[int64](ctx, "business_id")
			if err != nil {
				return err
			}
			for _, businessID := range businesses {
				outlets, err := db.Table("outlets").WhereEq("business_id", businessID).WhereEq("is_active", true).Pluck[int64](ctx, "id")
				if err != nil {
					return err
				}
				for _, outletID := range outlets {
					if err := db.Table("admin_outlets").Insert(ctx, db.Values{"user_id": user.ID, "business_id": businessID, "outlet_id": outletID, "created_at": now, "updated_at": now}); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
func dropLegacyRoles(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(t *schema.Blueprint) { t.DropColumn("role") }); err != nil {
		return err
	}
	return schema.Alter(ctx, "staff_assignments", func(t *schema.Blueprint) { t.DropColumn("kind") })
}

func requireUserRole(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(t *schema.Blueprint) { t.ForeignID("role_id").Change() })
}
