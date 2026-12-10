package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type Bootstrap interface {
	SuperAdminRole(context.Context) (models.Role, error)
	SuperAdminExists(context.Context, int64) (bool, error)
	CreateUser(context.Context, *models.User) error
}

type BootstrapDB struct{}

var _ Bootstrap = BootstrapDB{}

func (BootstrapDB) SuperAdminRole(ctx context.Context) (models.Role, error) {
	return model.Query[models.Role]().Where("slug", "=", models.SuperAdmin).First(ctx)
}

func (BootstrapDB) SuperAdminExists(ctx context.Context, roleID int64) (bool, error) {
	return model.Query[models.User]().Where("role_id", "=", roleID).Exists(ctx)
}

func (BootstrapDB) CreateUser(ctx context.Context, user *models.User) error {
	return model.Create(ctx, user)
}
