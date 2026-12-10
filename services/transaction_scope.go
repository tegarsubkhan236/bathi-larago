package services

import (
	"context"

	"app/models"
)

func workspaceOutletIDs(workspace map[string]any) []int64 {
	var ids []int64
	if outlet, ok := workspace["outlet"].(models.Outlet); ok {
		ids = append(ids, outlet.ID)
	}
	if outlets, ok := workspace["outlets"].([]models.Outlet); ok {
		for _, outlet := range outlets {
			ids = append(ids, outlet.ID)
		}
	}
	return ids
}

func (s *transactionService) workspace(ctx context.Context, user *models.User, id int64) (map[string]any, models.Business, error) {
	workspace, err := s.dashboard.View(ctx, user, id)
	if err != nil {
		return nil, models.Business{}, err
	}
	business, ok := workspace["business"].(models.Business)
	if !ok || business.ID != id {
		return nil, models.Business{}, ErrNotFound
	}
	return workspace, business, nil
}
