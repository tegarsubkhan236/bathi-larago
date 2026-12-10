package migrations

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUserAssignments(ctx context.Context) error {
	return schema.Create(ctx, "user_assignments", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.ForeignID("business_id").Constrained().CascadeOnDelete()
		t.ForeignID("outlet_id").Nullable()
		t.ForeignID("single_user_id").Nullable()
		t.String("scope_key")
		t.Timestamps()
		t.Foreign("outlet_id", "business_id").References("outlets", "id", "business_id").CascadeOnDelete()
		t.Unique("single_user_id")
		t.Unique("user_id", "business_id", "scope_key")
		t.Index("user_id", "business_id", "outlet_id")
	})
}

func copyUserAssignments(ctx context.Context) error {
	type membership struct {
		UserID, BusinessID   int64
		CreatedAt, UpdatedAt time.Time
	}
	admins, err := db.Table("admin_businesses").Get[membership](ctx)
	if err != nil {
		return err
	}
	for _, a := range admins {
		if err := db.Table("user_assignments").Insert(ctx, db.Values{"user_id": a.UserID, "business_id": a.BusinessID, "scope_key": "business", "created_at": a.CreatedAt, "updated_at": a.UpdatedAt}); err != nil {
			return err
		}
	}
	type outletAssignment struct {
		UserID, BusinessID, OutletID int64
		CreatedAt, UpdatedAt         time.Time
	}
	outlets, err := db.Table("admin_outlets").Get[outletAssignment](ctx)
	if err != nil {
		return err
	}
	for _, a := range outlets {
		if err := db.Table("user_assignments").Insert(ctx, db.Values{"user_id": a.UserID, "business_id": a.BusinessID, "outlet_id": a.OutletID, "scope_key": fmt.Sprintf("outlet:%d", a.OutletID), "created_at": a.CreatedAt, "updated_at": a.UpdatedAt}); err != nil {
			return err
		}
	}
	staff, err := db.Table("staff_assignments").Get[outletAssignment](ctx)
	if err != nil {
		return err
	}
	for _, a := range staff {
		if err := db.Table("user_assignments").Insert(ctx, db.Values{"user_id": a.UserID, "business_id": a.BusinessID, "outlet_id": a.OutletID, "single_user_id": a.UserID, "scope_key": fmt.Sprintf("outlet:%d", a.OutletID), "created_at": a.CreatedAt, "updated_at": a.UpdatedAt}); err != nil {
			return err
		}
	}
	return nil
}

func dropAdminOutlets(ctx context.Context) error     { return schema.Drop(ctx, "admin_outlets") }
func dropStaffAssignments(ctx context.Context) error { return schema.Drop(ctx, "staff_assignments") }
func dropAdminBusinesses(ctx context.Context) error  { return schema.Drop(ctx, "admin_businesses") }
