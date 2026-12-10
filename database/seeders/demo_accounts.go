package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

func demoAccounts(ctx context.Context) error {
	env := config.From(ctx).App.Env
	if env != config.Local && env != config.Testing {
		return fmt.Errorf("demo accounts may only be seeded in local or testing environments")
	}

	legacy, err := db.Table("ms_outlets").WhereEq("name", "Outlet Demo F&B").Exists(ctx)
	if err != nil {
		return err
	}
	if legacy {
		return fmt.Errorf("the previous demo dataset is still installed; use a clean local database for the new demo")
	}
	return db.Transaction(ctx, seedDemoAccounts)
}

func seedDemoAccounts(ctx context.Context) error {
	if _, err := demoUser(ctx, models.SuperAdmin, "Arman Wicaksono", "superadmin@bathi.test", true); err != nil {
		return err
	}
	admin, err := demoUser(ctx, models.Admin, "Intan Maharani", "admin@bathi.test", true)
	if err != nil {
		return err
	}
	for _, division := range demoDivisions {
		business, err := demoBusiness(ctx, division.code, division.name, division.kind)
		if err != nil {
			return err
		}
		for _, branch := range division.branches {
			outlet, err := demoOutlet(ctx, business.ID, branch.name)
			if err != nil {
				return err
			}
			if err := demoAdminAssignment(ctx, admin.ID, business.ID, outlet.ID); err != nil {
				return err
			}
			cashier, err := demoUser(ctx, models.Cashier, branch.cashier, branch.email, false)
			if err != nil {
				return err
			}
			if err := demoStaffAssignment(ctx, cashier.ID, business.ID, outlet.ID); err != nil {
				return err
			}
			if branch.code == "DGO" {
				staff, err := demoUser(ctx, "stock", "Raka Hidayat", "stock@bathi.test", false)
				if err != nil {
					return err
				}
				if err := demoStaffAssignment(ctx, staff.ID, business.ID, outlet.ID); err != nil {
					return err
				}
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
