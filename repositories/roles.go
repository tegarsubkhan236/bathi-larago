package repositories

import (
	"context"

	"go.laravel.com/db"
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
	CountPermissions(context.Context, []int64) (int, error)
	SyncGrants(context.Context, int64, []int64) error
	Transaction(context.Context, func(context.Context) error) error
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

func (RolesDB) CountPermissions(ctx context.Context, ids []int64) (int, error) {
	permissions, err := model.Query[models.Permission]().WhereIn("id", ids).Get(ctx)
	return len(permissions), err
}

func (RolesDB) SyncGrants(ctx context.Context, roleID int64, permissionIDs []int64) error {
	query := model.Query[models.RolePermission]().Where("role_id", "=", roleID)
	if len(permissionIDs) > 0 {
		query = query.WhereNotIn("permission_id", permissionIDs)
	}
	if _, err := query.Delete(ctx); err != nil {
		return err
	}
	existing, err := model.Query[models.RolePermission]().Where("role_id", "=", roleID).Get(ctx)
	if err != nil {
		return err
	}
	granted := make(map[int64]bool, len(existing))
	for _, grant := range existing {
		granted[grant.PermissionID] = true
	}
	for _, id := range permissionIDs {
		if granted[id] {
			continue
		}
		granted[id] = true
		grant := models.RolePermission{RoleID: roleID, PermissionID: id}
		if err := model.Create(ctx, &grant); err != nil {
			return err
		}
	}
	return nil
}

func (RolesDB) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return db.Transaction(ctx, fn)
}

func (RolesDB) RoleByID(ctx context.Context, id int64) (models.Role, error) {
	return model.Query[models.Role]().Where("id", "=", id).First(ctx)
}
func (RolesDB) SlugExists(ctx context.Context, slug string) (bool, error) {
	return model.Query[models.Role]().Where("slug", "=", slug).Exists(ctx)
}
