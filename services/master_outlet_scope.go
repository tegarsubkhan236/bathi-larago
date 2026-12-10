package services

import (
	"context"

	"app/models"
)

func (s *masterService) authorizeOutlet(ctx context.Context, user *models.User, table string, res resource, businessID, outletID int64, write bool) error {
	if outletID == 0 {
		return s.authorize(ctx, user, table, res, businessID)
	}
	if outletID < 0 || businessID <= 0 {
		return ErrNotFound
	}
	allowed, err := s.authorization.HasPermission(ctx, user, res.permission)
	if err != nil {
		return err
	}
	permission := res.permission
	if !allowed && !write && permission == "catalog.manage" {
		permission = "catalog.view"
	}
	if err := s.authorization.Permit(permission, businessID, outletID)(ctx, user); err != nil {
		return ErrNotFound
	}
	return nil
}

func (s *masterService) checkOutletRow(ctx context.Context, table string, id, outletID int64) error {
	if outletID == 0 {
		return nil
	}
	allowed, err := s.store.OutletContains(ctx, table, id, outletID)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrNotFound
	}
	return nil
}
