package services

import (
	"context"

	"app/models"
	"app/repositories"
)

type Dashboard interface {
	View(context.Context, *models.User, int64) (map[string]any, error)
}

type dashboardService struct {
	store         repositories.Dashboard
	authorization Authorization
}

var _ Dashboard = (*dashboardService)(nil)

func NewDashboard(store repositories.Dashboard, authorization Authorization) Dashboard {
	return &dashboardService{store: store, authorization: authorization}
}

func (s *dashboardService) View(ctx context.Context, user *models.User, businessID int64) (map[string]any, error) {
	if user == nil || !user.IsActive {
		return nil, ErrForbidden
	}
	role, err := s.store.ActiveRole(ctx, user.RoleID)
	if err != nil {
		return nil, ErrForbidden
	}
	super, err := s.authorization.IsSuperAdmin(ctx, user)
	if err != nil {
		return nil, err
	}
	can := map[string]bool{}
	for _, permission := range []string{"business.create", "admin.create", "admin.assign", "outlet.create", "staff.create", "role.manage", "catalog.manage", "catalog.view", "customer.manage", "supplier.manage", "price.manage", "stock.adjust", "recipe.manage", "dining.manage", "cash_register.manage", "payment_method.manage", "promotion.manage", "tax.manage", "sale.create", "payment.capture", "report.view", "shift.manage", "refund.create", "refund.approve", "purchase.manage", "receipt.manage", "transfer.manage", "stock.count"} {
		can[permission], err = s.authorization.HasPermission(ctx, user, permission)
		if err != nil {
			return nil, err
		}
	}
	for _, permission := range []string{"business.create", "admin.create", "admin.assign", "role.manage"} {
		can[permission] = can[permission] && super
	}
	navigationOutlets, err := s.store.NavigationOutlets(ctx, user.ID, user.IsAdmin, super)
	if err != nil {
		return nil, err
	}
	props := map[string]any{"user": user, "role": role.Slug, "isAdmin": user.IsAdmin, "can": can, "navigationOutlets": navigationOutlets}
	if !user.IsAdmin {
		assignment, err := s.store.StaffAssignment(ctx, user.ID)
		if err != nil || assignment.OutletID == nil {
			return nil, ErrForbidden
		}
		business, err := s.store.ActiveBusiness(ctx, assignment.BusinessID)
		if err != nil {
			return nil, ErrForbidden
		}
		outlet, err := s.store.ActiveOutlet(ctx, business.ID, *assignment.OutletID)
		if err != nil {
			return nil, ErrForbidden
		}
		props["business"], props["outlet"] = business, outlet
		return props, nil
	}
	if !super {
		memberships, err := s.store.BusinessAssignments(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		businesses := make([]models.Business, 0, len(memberships))
		for _, membership := range memberships {
			business, err := s.store.ActiveBusiness(ctx, membership.BusinessID)
			if err == nil {
				businesses = append(businesses, business)
			}
		}
		props["businesses"] = businesses
	} else {
		businesses, err := s.store.ActiveBusinesses(ctx)
		if err != nil {
			return nil, err
		}
		props["businesses"] = businesses
	}
	if businessID == 0 {
		return props, nil
	}
	if !super {
		assigned, err := s.store.BusinessAssignmentExists(ctx, user.ID, businessID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrNotFound
		}
	}
	business, err := s.store.ActiveBusiness(ctx, businessID)
	if err != nil {
		return nil, ErrNotFound
	}
	var ids []int64
	if !super {
		assignments, err := s.store.OutletAssignments(ctx, user.ID, business.ID)
		if err != nil {
			return nil, err
		}
		ids = make([]int64, 0, len(assignments))
		for _, assignment := range assignments {
			if assignment.OutletID != nil {
				ids = append(ids, *assignment.OutletID)
			}
		}
	}
	outlets, err := s.store.ActiveOutlets(ctx, business.ID, ids)
	if err != nil {
		return nil, err
	}
	props["business"], props["outlets"] = business, outlets
	roles, err := s.store.ActiveRoles(ctx)
	if err != nil {
		return nil, err
	}
	staffRoles := make([]models.Role, 0, len(roles))
	adminRoles := make([]models.Role, 0, len(roles))
	for _, item := range roles {
		if item.Slug != models.SuperAdmin && item.Slug != models.Admin && item.Slug != models.Staff {
			staffRoles = append(staffRoles, item)
		}
		if item.Slug == models.Admin || !item.IsSystem {
			adminRoles = append(adminRoles, item)
		}
	}
	props["staffRoles"], props["adminRoles"] = staffRoles, adminRoles
	return props, nil
}
