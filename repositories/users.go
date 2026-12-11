package repositories

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Users interface {
	Transaction(context.Context, func(context.Context) error) error
	BusinessMembers(context.Context, int64) ([]models.UserAssignment, error)
	OutletAssignments(context.Context, int64, int64) ([]models.UserAssignment, error)
	UsersByID(context.Context, []int64) ([]models.User, error)
	Roles(context.Context) ([]models.Role, error)
	Outlets(context.Context, int64) ([]models.Outlet, error)
	ActiveBusiness(context.Context, int64) (models.Business, error)
	ActiveOutlet(context.Context, int64, int64) (models.Outlet, error)
	RoleByID(context.Context, int64) (models.Role, error)
	EmailTaken(context.Context, string, int64) (bool, error)
	SaveUser(context.Context, *models.User) error
	MoveStaff(context.Context, int64, int64, int64) error
}

type UsersDB struct{}

var _ Users = UsersDB{}

func (UsersDB) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return db.Transaction(ctx, fn)
}

func (UsersDB) BusinessMembers(ctx context.Context, businessID int64) ([]models.UserAssignment, error) {
	return model.Query[models.UserAssignment]().Where("business_id", "=", businessID).Get(ctx)
}

func (UsersDB) OutletAssignments(ctx context.Context, userID, businessID int64) ([]models.UserAssignment, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).WhereNotNull("outlet_id").Get(ctx)
}

func (UsersDB) UsersByID(ctx context.Context, ids []int64) ([]models.User, error) {
	return model.Query[models.User]().WhereIn("id", ids).OrderBy("name").Get(ctx)
}

func (UsersDB) Roles(ctx context.Context) ([]models.Role, error) {
	return model.Query[models.Role]().Get(ctx)
}

func (UsersDB) Outlets(ctx context.Context, businessID int64) ([]models.Outlet, error) {
	return model.Query[models.Outlet]().Where("business_id", "=", businessID).Get(ctx)
}

func (UsersDB) ActiveBusiness(ctx context.Context, id int64) (models.Business, error) {
	return model.Query[models.Business]().Where("id", "=", id).Where("is_active", "=", true).First(ctx)
}

func (UsersDB) ActiveOutlet(ctx context.Context, businessID, outletID int64) (models.Outlet, error) {
	return model.Query[models.Outlet]().Where("id", "=", outletID).Where("business_id", "=", businessID).Where("is_active", "=", true).First(ctx)
}

func (UsersDB) RoleByID(ctx context.Context, id int64) (models.Role, error) {
	return model.Query[models.Role]().Where("id", "=", id).First(ctx)
}

func (UsersDB) EmailTaken(ctx context.Context, email string, exceptUserID int64) (bool, error) {
	return model.Query[models.User]().Where("email", "=", email).Where("id", "!=", exceptUserID).Exists(ctx)
}

func (UsersDB) SaveUser(ctx context.Context, user *models.User) error {
	return model.Save(ctx, user)
}

func (UsersDB) MoveStaff(ctx context.Context, userID, businessID, outletID int64) error {
	_, err := db.Table("cr_user_assignments").
		WhereEq("user_id", userID).
		WhereEq("business_id", businessID).
		Update(ctx, db.Values{"outlet_id": outletID, "scope_key": fmt.Sprintf("outlet:%d", outletID)})
	return err
}
