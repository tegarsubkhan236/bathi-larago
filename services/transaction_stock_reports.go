package services

import (
	"context"
	"fmt"
	"slices"

	"app/models"
	"app/repositories"
)

func (s *transactionService) stockReport(ctx context.Context, workspace map[string]any, divisionID int64, outletIDs []int64, query TransactionQuery, page int64) (TransactionPage, error) {
	byOutlet := query.Module == "balances" && query.Group == "outlet"
	if query.OutletID < 0 || query.LocationID < 0 || (query.Group != "" && !byOutlet) || (byOutlet && query.LocationID != 0) {
		return nil, ErrBadInput
	}
	outlets, _ := workspace["outlets"].([]models.Outlet)
	if outlet, ok := workspace["outlet"].(models.Outlet); ok {
		outlets = []models.Outlet{outlet}
	}
	if query.OutletID != 0 && !slices.Contains(outletIDs, query.OutletID) {
		return nil, ErrNotFound
	}
	locations, err := s.store.StockReportLocations(ctx, divisionID, outletIDs)
	if err != nil {
		return nil, fmt.Errorf("list stock report locations: %w", err)
	}
	if query.LocationID != 0 && !slices.ContainsFunc(locations, func(location repositories.StockChoice) bool {
		return location.ID == query.LocationID && (query.OutletID == 0 || location.OutletID == query.OutletID)
	}) {
		return nil, ErrNotFound
	}
	if query.OutletID != 0 {
		outletIDs = []int64{query.OutletID}
	}
	filter := repositories.StockReportFilter{
		DivisionID: divisionID,
		OutletIDs:  outletIDs,
		LocationID: query.LocationID,
		ByOutlet:   byOutlet,
		Offset:     (page - 1) * 25,
	}
	title, list := "Saldo stok", s.store.StockBalances
	if query.Module == "movements" {
		title, list = "Mutasi stok", s.store.StockMovements
	}
	rows, err := list(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list stock %s: %w", query.Module, err)
	}
	return TransactionPage{
		"workspace": workspace, "title": title, "module": query.Module, "page": page, "hasNext": len(rows) > 25,
		"rows": rows[:min(25, len(rows))],
		"stockFilters": map[string]any{
			"outlets": outlets, "locations": locations, "outletId": query.OutletID,
			"locationId": query.LocationID, "group": query.Group,
		},
	}, nil
}
