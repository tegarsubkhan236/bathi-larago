package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Dashboard interface {
	NavigationOutlets(context.Context, int64, bool, bool) ([]NavigationOutlet, error)
	ActiveRole(context.Context, int64) (models.Role, error)
	StaffAssignment(context.Context, int64) (models.UserAssignment, error)
	ActiveBusiness(context.Context, int64) (models.Business, error)
	ActiveOutlet(context.Context, int64, int64) (models.Outlet, error)
	BusinessAssignments(context.Context, int64) ([]models.UserAssignment, error)
	BusinessAssignmentExists(context.Context, int64, int64) (bool, error)
	OutletAssignments(context.Context, int64, int64) ([]models.UserAssignment, error)
	ActiveBusinesses(context.Context) ([]models.Business, error)
	ActiveOutlets(context.Context, int64, []int64) ([]models.Outlet, error)
	ActiveRoles(context.Context) ([]models.Role, error)
}

type DashboardDB struct{}

var _ Dashboard = DashboardDB{}

func (DashboardDB) ActiveRole(ctx context.Context, id int64) (models.Role, error) {
	return model.Query[models.Role]().Where("id", "=", id).Where("is_active", "=", true).First(ctx)
}

func (DashboardDB) StaffAssignment(ctx context.Context, userID int64) (models.UserAssignment, error) {
	return model.Query[models.UserAssignment]().Where("single_user_id", "=", userID).First(ctx)
}

func (DashboardDB) ActiveBusiness(ctx context.Context, id int64) (models.Business, error) {
	return model.Query[models.Business]().Where("id", "=", id).Where("is_active", "=", true).First(ctx)
}

func (DashboardDB) ActiveOutlet(ctx context.Context, businessID, outletID int64) (models.Outlet, error) {
	return model.Query[models.Outlet]().Where("id", "=", outletID).Where("business_id", "=", businessID).Where("is_active", "=", true).First(ctx)
}

func (DashboardDB) BusinessAssignments(ctx context.Context, userID int64) ([]models.UserAssignment, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("scope_key", "=", "business").Get(ctx)
}

func (DashboardDB) BusinessAssignmentExists(ctx context.Context, userID, businessID int64) (bool, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).Where("scope_key", "=", "business").Exists(ctx)
}

func (DashboardDB) OutletAssignments(ctx context.Context, userID, businessID int64) ([]models.UserAssignment, error) {
	return model.Query[models.UserAssignment]().Where("user_id", "=", userID).Where("business_id", "=", businessID).WhereNotNull("outlet_id").Get(ctx)
}

func (DashboardDB) ActiveBusinesses(ctx context.Context) ([]models.Business, error) {
	return model.Query[models.Business]().Where("is_active", "=", true).Get(ctx)
}

func (DashboardDB) ActiveOutlets(ctx context.Context, businessID int64, ids []int64) ([]models.Outlet, error) {
	query := model.Query[models.Outlet]().Where("business_id", "=", businessID).Where("is_active", "=", true)
	if ids != nil {
		query = query.WhereIn("id", ids)
	}
	return query.Get(ctx)
}

func (DashboardDB) ActiveRoles(ctx context.Context) ([]models.Role, error) {
	return model.Query[models.Role]().Where("is_active", "=", true).Get(ctx)
}

type NavigationOutlet struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	BusinessID int64  `db:"business_id" json:"businessId"`
	Kind       string `json:"kind"`
}

func (DashboardDB) NavigationOutlets(ctx context.Context, userID int64, admin, super bool) ([]NavigationOutlet, error) {
	return db.Select[NavigationOutlet](ctx, `SELECT o.id,o.name,o.business_id,d.kind
        FROM ms_outlets o JOIN ms_divisions d ON d.id=o.business_id
        WHERE o.is_active=1 AND d.is_active=1 AND (? OR EXISTS (
            SELECT 1 FROM cr_user_assignments a WHERE a.user_id=? AND a.business_id=d.id AND a.outlet_id=o.id
            AND ((? AND EXISTS (SELECT 1 FROM cr_user_assignments b WHERE b.user_id=a.user_id AND b.business_id=d.id AND b.scope_key='business'))
                OR (NOT ? AND a.single_user_id=a.user_id))
        )) ORDER BY o.name,o.id`, super, userID, admin, admin)
}
