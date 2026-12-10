package services

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/repositories"
)

type Authorization interface {
	IsSuperAdmin(context.Context, *models.User) (bool, error)
	HasPermission(context.Context, *models.User, string) (bool, error)
	Permit(string, int64, int64) auth.Ability[models.User]
}

type authorizationService struct{ store repositories.Authorization }

var _ Authorization = (*authorizationService)(nil)

func NewAuthorization(store repositories.Authorization) Authorization {
	return &authorizationService{store: store}
}

func (s *authorizationService) IsSuperAdmin(ctx context.Context, user *models.User) (bool, error) {
	if user == nil || !user.IsActive || !user.IsAdmin {
		return false, nil
	}
	role, err := s.store.RoleByID(ctx, user.RoleID)
	if err != nil {
		return false, err
	}
	return role.IsActive && role.Slug == models.SuperAdmin, nil
}

func (s *authorizationService) HasPermission(ctx context.Context, user *models.User, slug string) (bool, error) {
	if user == nil || !user.IsActive {
		return false, nil
	}
	role, err := s.store.RoleByID(ctx, user.RoleID)
	if err != nil {
		return false, err
	}
	if !role.IsActive {
		return false, nil
	}
	super, err := s.IsSuperAdmin(ctx, user)
	if err != nil || super {
		return super, err
	}
	permission, err := s.store.PermissionBySlug(ctx, slug)
	if err != nil {
		return false, err
	}
	return s.store.GrantExists(ctx, user.RoleID, permission.ID)
}

func (s *authorizationService) Permit(slug string, businessID, outletID int64) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user == nil {
			return auth.Allow(false)
		}
		if !user.IsAdmin && (slug == "business.create" || slug == "admin.create" || slug == "admin.assign" || slug == "outlet.create" || slug == "staff.create" || slug == "role.manage" || slug == "permission.manage") {
			return auth.Allow(false)
		}
		allowed, err := s.HasPermission(ctx, user, slug)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Allow(false)
		}
		if businessID == 0 {
			return nil
		}
		active, err := s.store.BusinessActive(ctx, businessID)
		if err != nil {
			return err
		}
		if !active {
			return auth.Allow(false)
		}
		if outletID != 0 {
			active, err = s.store.OutletActive(ctx, businessID, outletID)
			if err != nil {
				return err
			}
			if !active {
				return auth.Allow(false)
			}
		}
		super, err := s.IsSuperAdmin(ctx, user)
		if err != nil || super {
			return err
		}
		if user.IsAdmin {
			assigned, err := s.store.BusinessAssignmentExists(ctx, user.ID, businessID)
			if err != nil {
				return err
			}
			if !assigned {
				return auth.Allow(false)
			}
			if outletID == 0 {
				return nil
			}
			assigned, err = s.store.OutletAssignmentExists(ctx, user.ID, businessID, outletID)
			if err != nil {
				return err
			}
			return auth.Allow(assigned)
		}
		if outletID == 0 {
			return auth.Allow(false)
		}
		assigned, err := s.store.StaffAssignmentExists(ctx, user.ID, businessID, outletID)
		if err != nil {
			return err
		}
		return auth.Allow(assigned)
	}
}
