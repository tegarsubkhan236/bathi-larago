package repositories

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Access interface {
	EmailExists(context.Context, string) (bool, error)
	Transaction(context.Context, func(context.Context) error) error
	CreateBusiness(context.Context, *models.Business) error
	ActiveBusiness(context.Context, int64) (models.Business, error)
	ActiveOutlet(context.Context, int64, int64) (models.Outlet, error)
	CreateOutlet(context.Context, *models.Outlet) error
	RoleByID(context.Context, int64) (models.Role, error)
	ActiveAdminRole(context.Context, int64) (models.Role, error)
	AdminByEmail(context.Context, string) (models.User, error)
	CreateUser(context.Context, *models.User) error
	BusinessAssignmentExists(context.Context, int64, int64) (bool, error)
	OutletAssignmentExists(context.Context, int64, int64, int64) (bool, error)
	CreateAssignment(context.Context, *models.UserAssignment) error
}

type AccessDB struct{}

var _ Access = AccessDB{}

func (AccessDB) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return db.Transaction(ctx, fn)
}

func (AccessDB) CreateBusiness(ctx context.Context, business *models.Business) error {
	return model.Create(ctx, business)
}

func (AccessDB) ActiveBusiness(ctx context.Context, id int64) (models.Business, error) {
	return model.Query[models.Business]().Where("id", "=", id).Where("is_active", "=", true).First(ctx)
}

func (AccessDB) ActiveOutlet(ctx context.Context, businessID, outletID int64) (models.Outlet, error) {
	return model.Query[models.Outlet]().Where("id", "=", outletID).Where("business_id", "=", businessID).Where("is_active", "=", true).First(ctx)
}

func (AccessDB) CreateOutlet(ctx context.Context, outlet *models.Outlet) error {
	return model.Create(ctx, outlet)
}

func (AccessDB) RoleByID(ctx context.Context, id int64) (models.Role, error) {
	return model.Query[models.Role]().Where("id", "=", id).First(ctx)
}

func (AccessDB) ActiveAdminRole(ctx context.Context, id int64) (models.Role, error) {
	query := model.Query[models.Role]().Where("is_active", "=", true)
	if id == 0 {
		query = query.Where("slug", "=", models.Admin)
	} else {
		query = query.Where("id", "=", id)
	}
	return query.First(ctx)
}

func (AccessDB) AdminByEmail(ctx context.Context, email string) (models.User, error) {
	return model.Query[models.User]().Where("email", "=", strings.ToLower(strings.TrimSpace(email))).Where("is_admin", "=", true).Where("is_active", "=", true).First(ctx)
}

func (AccessDB) CreateUser(ctx context.Context, user *models.User) error {
	return model.Create(ctx, user)
}

func (AccessDB) BusinessAssignmentExists(ctx context.Context, userID, businessID int64) (bool, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).Where("scope_key", "=", "business").Exists(ctx)
}

func (AccessDB) OutletAssignmentExists(ctx context.Context, userID, businessID, outletID int64) (bool, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).Where("outlet_id", "=", outletID).Exists(ctx)
}

func (AccessDB) CreateAssignment(ctx context.Context, assignment *models.UserAssignment) error {
	return model.Create(ctx, assignment)
}

func (AccessDB) EmailExists(ctx context.Context, email string) (bool, error) {
	return model.Query[models.User]().Where("email", "=", email).Exists(ctx)
}
