package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type Authorization interface {
	RoleByID(context.Context, int64) (models.Role, error)
	PermissionBySlug(context.Context, string) (models.Permission, error)
	GrantExists(context.Context, int64, int64) (bool, error)
	BusinessActive(context.Context, int64) (bool, error)
	OutletActive(context.Context, int64, int64) (bool, error)
	BusinessAssignmentExists(context.Context, int64, int64) (bool, error)
	OutletAssignmentExists(context.Context, int64, int64, int64) (bool, error)
	StaffAssignmentExists(context.Context, int64, int64, int64) (bool, error)
}

type AuthorizationDB struct{}

var _ Authorization = AuthorizationDB{}

func (AuthorizationDB) RoleByID(ctx context.Context, id int64) (models.Role, error) {
	return model.Query[models.Role]().Where("id", "=", id).First(ctx)
}

func (AuthorizationDB) PermissionBySlug(ctx context.Context, slug string) (models.Permission, error) {
	return model.Query[models.Permission]().Where("slug", "=", slug).First(ctx)
}

func (AuthorizationDB) GrantExists(ctx context.Context, roleID, permissionID int64) (bool, error) {
	return model.Query[models.RolePermission]().Where("role_id", "=", roleID).Where("permission_id", "=", permissionID).Exists(ctx)
}

func (AuthorizationDB) BusinessActive(ctx context.Context, businessID int64) (bool, error) {
	return model.Query[models.Business]().Where("id", "=", businessID).Where("is_active", "=", true).Exists(ctx)
}

func (AuthorizationDB) OutletActive(ctx context.Context, businessID, outletID int64) (bool, error) {
	return model.Query[models.Outlet]().Where("id", "=", outletID).Where("business_id", "=", businessID).Where("is_active", "=", true).Exists(ctx)
}

func (AuthorizationDB) BusinessAssignmentExists(ctx context.Context, userID, businessID int64) (bool, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).Where("scope_key", "=", "business").Exists(ctx)
}

func (AuthorizationDB) OutletAssignmentExists(ctx context.Context, userID, businessID, outletID int64) (bool, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).Where("outlet_id", "=", outletID).Exists(ctx)
}

func (AuthorizationDB) StaffAssignmentExists(ctx context.Context, userID, businessID, outletID int64) (bool, error) {
	return model.Query[models.UserAssignment]().Where("single_user_id", "=", userID).Where("business_id", "=", businessID).Where("outlet_id", "=", outletID).Exists(ctx)
}
