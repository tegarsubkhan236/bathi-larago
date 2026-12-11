package services

import (
	"context"
	"slices"

	"app/models"
)

// scopeOutlets narrows the workspace outlets to the outlet picked in the sidebar.
func scopeOutlets(outletIDs []int64, outletID int64) ([]int64, error) {
	switch {
	case outletID == 0:
		return outletIDs, nil
	case outletID < 0:
		return nil, ErrBadInput
	case !slices.Contains(outletIDs, outletID):
		return nil, ErrNotFound
	}
	return []int64{outletID}, nil
}

func scopedOutlets(workspace map[string]any, outletIDs []int64) []models.Outlet {
	outlets, _ := workspace["outlets"].([]models.Outlet)
	if outlet, ok := workspace["outlet"].(models.Outlet); ok {
		outlets = []models.Outlet{outlet}
	}
	return slices.DeleteFunc(slices.Clone(outlets), func(outlet models.Outlet) bool {
		return !slices.Contains(outletIDs, outlet.ID)
	})
}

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
