package posfixture

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

func demoAccounts(ctx context.Context) error {
	env := config.From(ctx).App.Env
	if env != config.Local && env != config.Testing {
		return fmt.Errorf("demo accounts may only be seeded in local or testing environments")
	}

	food, err := demoBusiness(ctx, "FNB", "F&B", models.FoodBeverage)
	if err != nil {
		return err
	}
	retail, err := demoBusiness(ctx, "MINIMARKET", "Minimarket", models.Retail)
	if err != nil {
		return err
	}
	vape, err := demoBusiness(ctx, "VAPESTORE", "Vapestore", models.Retail)
	if err != nil {
		return err
	}
	foodOutlet, err := demoOutlet(ctx, food.ID, "Outlet Demo F&B")
	if err != nil {
		return err
	}
	retailOutlet, err := demoOutlet(ctx, retail.ID, "Outlet Demo Retail")
	if err != nil {
		return err
	}
	vapeOutlet, err := demoOutlet(ctx, vape.ID, "Outlet Demo Vapestore")
	if err != nil {
		return err
	}

	for _, account := range []struct {
		role, name, email    string
		admin                bool
		businessID, outletID int64
	}{
		{models.SuperAdmin, "Super Admin Demo", "superadmin@bathi.test", true, 0, 0},
		{models.Admin, "Admin Demo", "admin@bathi.test", true, 0, 0},
		{models.Cashier, "Kasir F&B Demo", "cashier@bathi.test", false, food.ID, foodOutlet.ID},
		{models.Cashier, "Kasir Minimarket Demo", "sales@bathi.test", false, retail.ID, retailOutlet.ID},
		{models.Cashier, "Kasir Vapestore Demo", "vape-sales@bathi.test", false, vape.ID, vapeOutlet.ID},
		{"stock", "Petugas Stok Demo", "stock@bathi.test", false, food.ID, foodOutlet.ID},
	} {
		user, err := demoUser(ctx, account.role, account.name, account.email, account.admin)
		if err != nil {
			return err
		}
		if account.admin && account.role == models.Admin {
			for _, assignment := range []struct{ businessID, outletID int64 }{{food.ID, foodOutlet.ID}, {retail.ID, retailOutlet.ID}, {vape.ID, vapeOutlet.ID}} {
				if err := demoAdminAssignment(ctx, user.ID, assignment.businessID, assignment.outletID); err != nil {
					return err
				}
			}
		} else if !account.admin {
			if err := demoStaffAssignment(ctx, user.ID, account.businessID, account.outletID); err != nil {
				return err
			}
		}
	}
	return nil
}

func demoBusiness(ctx context.Context, code, name, kind string) (models.Business, error) {
	query := model.Query[models.Business]().Where("code", "=", code)
	exists, err := query.Exists(ctx)
	if err != nil {
		return models.Business{}, err
	}
	if exists {
		business, err := query.First(ctx)
		if err != nil {
			return business, err
		}
		if business.Kind != kind || business.Name != name {
			return business, fmt.Errorf("demo business %q has a different kind", name)
		}
		return business, nil
	}
	business := models.Business{Code: &code, Name: name, Kind: kind, IsActive: true}
	err = model.Create(ctx, &business)
	return business, err
}

func demoOutlet(ctx context.Context, businessID int64, name string) (models.Outlet, error) {
	query := model.Query[models.Outlet]().Where("business_id", "=", businessID).Where("name", "=", name)
	exists, err := query.Exists(ctx)
	if err != nil {
		return models.Outlet{}, err
	}
	if exists {
		return query.First(ctx)
	}
	outlet := models.Outlet{BusinessID: businessID, Name: name, IsActive: true}
	err = model.Create(ctx, &outlet)
	return outlet, err
}

func demoUser(ctx context.Context, roleSlug, name, email string, admin bool) (models.User, error) {
	role, err := model.Query[models.Role]().Where("slug", "=", roleSlug).First(ctx)
	if err != nil {
		return models.User{}, err
	}
	query := model.Query[models.User]().Where("email", "=", email)
	exists, err := query.Exists(ctx)
	if err != nil {
		return models.User{}, err
	}
	if exists {
		user, err := query.First(ctx)
		if err != nil {
			return user, err
		}
		if user.IsAdmin != admin {
			return user, fmt.Errorf("demo email %q belongs to another role", email)
		}
		changed := false
		if user.RoleID != role.ID {
			if roleSlug != models.Cashier || (email != "sales@bathi.test" && email != "vape-sales@bathi.test") {
				return user, fmt.Errorf("demo email %q belongs to another role", email)
			}
			oldRole, err := model.Query[models.Role]().Where("id", "=", user.RoleID).First(ctx)
			if err != nil || oldRole.Slug != models.Sales {
				return user, fmt.Errorf("demo email %q does not have the previous sales role", email)
			}
			user.RoleID = role.ID
			changed = true
		}
		if user.Name != name {
			user.Name = name
			changed = true
		}
		if changed {
			if err := model.Save(ctx, &user); err != nil {
				return user, err
			}
		}
		return user, nil
	}
	password, err := hash.Make(ctx, "admin123")
	if err != nil {
		return models.User{}, err
	}
	user := models.User{Name: name, Email: email, Password: password, RoleID: role.ID, IsAdmin: admin, IsActive: true}
	err = model.Create(ctx, &user)
	return user, err
}

func demoAdminAssignment(ctx context.Context, userID, businessID, outletID int64) error {
	businessQuery := model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).Where("scope_key", "=", "business")
	exists, err := businessQuery.Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		membership := models.BusinessAssignment(userID, businessID)
		if err := model.Create(ctx, &membership); err != nil {
			return err
		}
	}
	outletQuery := model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).Where("outlet_id", "=", outletID)
	exists, err = outletQuery.Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		assignment := models.OutletAssignment(userID, businessID, outletID, false)
		return model.Create(ctx, &assignment)
	}
	return nil
}

func demoStaffAssignment(ctx context.Context, userID, businessID, outletID int64) error {
	query := model.Query[models.UserAssignment]().Where("single_user_id", "=", userID)
	exists, err := query.Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		assignment, err := query.First(ctx)
		if err != nil {
			return err
		}
		if assignment.BusinessID != businessID || assignment.OutletID == nil || *assignment.OutletID != outletID {
			return fmt.Errorf("demo staff %d has another assignment", userID)
		}
		return nil
	}
	assignment := models.OutletAssignment(userID, businessID, outletID, true)
	return model.Create(ctx, &assignment)
}
