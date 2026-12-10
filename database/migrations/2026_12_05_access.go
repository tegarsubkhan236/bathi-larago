package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUserAccess(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(t *schema.Blueprint) {
		t.String("role").Default("staff")
		t.Boolean("is_active").Default(false)
	})
}

func createBusinesses(ctx context.Context) error {
	return schema.Create(ctx, "businesses", func(t *schema.Blueprint) {
		t.ID()
		t.String("code").Nullable().Unique()
		t.String("name")
		t.String("kind").Default("food_beverage")
		t.Boolean("is_active").Default(true)
		t.Timestamps()
	})
}

func createOutlets(ctx context.Context) error {
	return schema.Create(ctx, "outlets", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("business_id").Constrained().CascadeOnDelete()
		t.String("name")
		t.Boolean("is_active").Default(true)
		t.Timestamps()
		t.Unique("id", "business_id")
	})
}

func createAdminBusinesses(ctx context.Context) error {
	return schema.Create(ctx, "admin_businesses", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.ForeignID("business_id").Constrained().CascadeOnDelete()
		t.Timestamps()
		t.Unique("user_id", "business_id")
	})
}

func createStaffAssignments(ctx context.Context) error {
	return schema.Create(ctx, "staff_assignments", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.ForeignID("business_id").Constrained().CascadeOnDelete()
		t.ForeignID("outlet_id").Constrained().CascadeOnDelete()
		t.String("kind")
		t.Timestamps()
		t.Foreign("outlet_id", "business_id").References("outlets", "id", "business_id").CascadeOnDelete()
		t.Unique("user_id")
		t.Index("business_id", "outlet_id")
	})
}

func createLoginOTPs(ctx context.Context) error {
	return schema.Create(ctx, "login_otps", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained().CascadeOnDelete()
		t.String("code_hash")
		t.Timestamp("expires_at")
		t.Integer("attempts").Default(0)
		t.Timestamp("used_at").Nullable()
		t.Timestamps()
		t.Index("user_id", "created_at")
	})
}
