package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDemoAccountsSeederCreatesOperationalRoles(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	ctx := client.Context()
	previousRole, err := model.Query[models.Role]().Where("slug", "=", models.Sales).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	retailCashier, err := model.Query[models.User]().Where("email", "=", "sales@bathi.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	retailCashier.RoleID = previousRole.ID
	if err := model.Save(ctx, &retailCashier); err != nil {
		t.Fatal(err)
	}
	client.Seed("fixture-accounts")

	for email, slug := range map[string]string{
		"superadmin@bathi.test": models.SuperAdmin, "admin@bathi.test": models.Admin,
		"cashier@bathi.test": models.Cashier, "sales@bathi.test": models.Cashier, "vape-sales@bathi.test": models.Cashier,
		"stock@bathi.test": "stock",
	} {
		role, err := model.Query[models.Role]().Where("slug", "=", slug).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		user, err := model.Query[models.User]().Where("email", "=", email).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if user.RoleID != role.ID || !user.IsActive {
			t.Fatalf("demo user %s has the wrong role or is inactive", email)
		}
		if email == "sales@bathi.test" && user.ID != retailCashier.ID {
			t.Fatal("reseeding replaced the retail cashier account")
		}
	}
	for _, email := range []string{"staff@bathi.test", "service@bathi.test", "kitchen@bathi.test", "supervisor@bathi.test"} {
		exists, err := model.Query[models.User]().Where("email", "=", email).Exists(ctx)
		if err != nil || exists {
			t.Fatalf("unexpected demo account %s: %v", email, err)
		}
	}
	for _, division := range []struct{ code, kind string }{{"MINIMARKET", models.Retail}, {"VAPESTORE", models.Retail}, {"FNB", models.FoodBeverage}} {
		business, err := model.Query[models.Business]().Where("code", "=", division.code).First(client.Context())
		if err != nil || business.Kind != division.kind {
			t.Fatalf("division %s is missing or has the wrong mechanism: %v", division.code, err)
		}
	}
	divisionCount, err := model.Query[models.Business]().Count(client.Context())
	if err != nil || divisionCount != 3 {
		t.Fatalf("division count = %d, want 3: %v", divisionCount, err)
	}
	admin, err := model.Query[models.User]().Where("email", "=", "admin@bathi.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	businesses, err := model.Query[models.UserAssignment]().Where("user_id", "=", admin.ID).Where("scope_key", "=", "business").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	outlets, err := model.Query[models.UserAssignment]().Where("user_id", "=", admin.ID).WhereNotNull("outlet_id").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if businesses != 3 || outlets != 3 {
		t.Fatalf("admin assignment count = %d businesses, %d outlets", businesses, outlets)
	}
}
