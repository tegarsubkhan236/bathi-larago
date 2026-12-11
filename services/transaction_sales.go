package services

import (
	"context"

	"app/models"
)

const (
	recentSales  = 5
	salesPerPage = 25
)

type SaleQuery struct {
	BusinessID int64 `json:"business_id"`
	OutletID   int64 `json:"outlet_id"`
	Page       int64 `json:"page"`
}

func (s *transactionService) Sales(ctx context.Context, user *models.User, query SaleQuery) (TransactionPage, error) {
	if query.Page > 1000000 {
		return nil, ErrBadInput
	}
	workspace, business, err := s.salesWorkspace(ctx, user, query.BusinessID)
	if err != nil {
		return nil, err
	}
	outletIDs, err := scopeOutlets(workspaceOutletIDs(workspace), query.OutletID)
	if err != nil {
		return nil, err
	}
	page := max(query.Page, 1)
	sales, err := s.store.Sales(ctx, business.ID, outletIDs, salesPerPage+1, (page-1)*salesPerPage)
	if err != nil {
		return nil, err
	}
	more := len(sales) > salesPerPage
	if more {
		sales = sales[:salesPerPage]
	}
	return TransactionPage{"workspace": workspace, "sales": sales, "page": page, "hasNext": more}, nil
}

func (s *transactionService) Sale(ctx context.Context, user *models.User, query SaleQuery, id int64) (TransactionPage, error) {
	workspace, business, err := s.salesWorkspace(ctx, user, query.BusinessID)
	if err != nil {
		return nil, err
	}
	sale, err := s.store.Sale(ctx, business.ID, workspaceOutletIDs(workspace), id)
	if err != nil {
		return nil, err
	}
	if sale == nil {
		return nil, ErrNotFound
	}
	lines, err := s.store.SaleLines(ctx, sale.ID)
	if err != nil {
		return nil, err
	}
	payments, err := s.store.SalePayments(ctx, sale.ID)
	if err != nil {
		return nil, err
	}
	return TransactionPage{"workspace": workspace, "sale": sale, "lines": lines, "payments": payments}, nil
}

func (s *transactionService) salesWorkspace(ctx context.Context, user *models.User, businessID int64) (map[string]any, models.Business, error) {
	workspace, business, _, err := s.browseWorkspace(ctx, user, businessID)
	if err != nil {
		return nil, models.Business{}, err
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can["sale.create"] && !can["report.view"] {
		return nil, models.Business{}, ErrForbidden
	}
	return workspace, business, nil
}
