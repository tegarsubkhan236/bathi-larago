package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type Roles interface {
	RoleByID(context.Context, int64) (models.Role, error)
	SlugExists(context.Context, string) (bool, error)
	AllRoles(context.Context) ([]models.Role, error)
	AllPermissions(context.Context) ([]models.Permission, error)
	AllGrants(context.Context) ([]models.RolePermission, error)
	CreateRole(context.Context, *models.Role) error
	SaveRole(context.Context, *models.Role) error
	PermissionExists(context.Context, int64) (bool, error)
	GrantExists(context.Context, int64, int64) (bool, error)
	CreateGrant(context.Context, *models.RolePermission) error
	DeleteGrant(context.Context, int64, int64) error
}

type RolesDB struct{}

var _ Roles = RolesDB{}

func (RolesDB) AllRoles(ctx context.Context) ([]models.Role, error) {
	return model.Query[models.Role]().Get(ctx)
}

func (RolesDB) AllPermissions(ctx context.Context) ([]models.Permission, error) {
	return model.Query[models.Permission]().Get(ctx)
}

func (RolesDB) AllGrants(ctx context.Context) ([]models.RolePermission, error) {
	return model.Query[models.RolePermission]().Get(ctx)
}

func (RolesDB) CreateRole(ctx context.Context, role *models.Role) error {
	return model.Create(ctx, role)
}
func (RolesDB) SaveRole(ctx context.Context, role *models.Role) error { return model.Save(ctx, role) }

func (RolesDB) PermissionExists(ctx context.Context, id int64) (bool, error) {
	return model.Query[models.Permission]().Where("id", "=", id).Exists(ctx)
}

func (RolesDB) GrantExists(ctx context.Context, roleID, permissionID int64) (bool, error) {
	return model.Query[models.RolePermission]().Where("role_id", "=", roleID).Where("permission_id", "=", permissionID).Exists(ctx)
}

func (RolesDB) CreateGrant(ctx context.Context, grant *models.RolePermission) error {
	return model.Create(ctx, grant)
}

func (RolesDB) DeleteGrant(ctx context.Context, roleID, permissionID int64) error {
	_, err := model.Query[models.RolePermission]().Where("role_id", "=", roleID).Where("permission_id", "=", permissionID).Delete(ctx)
	return err
}

func (RolesDB) RoleByID(ctx context.Context, id int64) (models.Role, error) {
	return model.Query[models.Role]().Where("id", "=", id).First(ctx)
}
func (RolesDB) SlugExists(ctx context.Context, slug string) (bool, error) {
	return model.Query[models.Role]().Where("slug", "=", slug).Exists(ctx)
}
