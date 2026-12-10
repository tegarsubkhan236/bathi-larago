package services

import (
	"context"
	"errors"

	"app/models"
	"app/repositories"
)

type TransactionPage map[string]any
type TransactionNotice struct {
	BusinessID           int64
	Module, Key, Message string
}

func (n TransactionNotice) withMessage(key, message string) TransactionNotice {
	n.Key = key
	n.Message = message
	return n
}

type Transactions interface {
	Index(context.Context, *models.User, TransactionQuery) (TransactionPage, error)
	Checkout(context.Context, *models.User, CheckoutInput) (TransactionNotice, error)
	Cash(context.Context, *models.User, CashInput) (TransactionNotice, error)
	StockCount(context.Context, *models.User, StockCountInput) (TransactionNotice, error)
	Procurement(context.Context, *models.User, ProcurementInput, bool) (TransactionNotice, error)
	Transfer(context.Context, *models.User, TransferInput, bool) (TransactionNotice, error)
	RequestReturn(context.Context, *models.User, ReturnInput, bool) (TransactionNotice, error)
	UpdateReturn(context.Context, *models.User, ReturnActionInput) (TransactionNotice, error)
}
type transactionService struct {
	store     repositories.Transactions
	dashboard Dashboard
}

func NewTransactions(store repositories.Transactions, dashboard Dashboard) Transactions {
	return &transactionService{store, dashboard}
}

type TransactionQuery struct {
	BusinessID int64  `json:"business_id"`
	Module     string `json:"module"`
	SaleID     int64  `json:"sale_id"`
	Page       int64  `json:"page"`
	OutletID   int64  `json:"outlet_id"`
	LocationID int64  `json:"location_id"`
	Group      string `json:"group"`
}

func (s *transactionService) Index(ctx context.Context, user *models.User, query TransactionQuery) (TransactionPage, error) {
	if query.Page > 1000000 {
		return nil, ErrBadInput
	}
	workspace, err := s.dashboard.View(ctx, user, query.BusinessID)
	if errors.Is(err, ErrForbidden) {
		return nil, ErrForbidden
	}
	if errors.Is(err, ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	business, hasBusiness := workspace["business"].(models.Business)
	if hasBusiness && query.BusinessID != 0 && query.BusinessID != business.ID {
		return nil, ErrNotFound
	}
	outletIDs := workspaceOutletIDs(workspace)
	page := max(query.Page, 1)
	can, _ := workspace["can"].(map[string]bool)
	if query.Module == "balances" || query.Module == "movements" {
		if !can["stock.count"] {
			return nil, ErrForbidden
		}
		return s.stockReport(ctx, workspace, business.ID, outletIDs, query, page)
	}
	if query.Module != "" {
		view, ok := s.store.Operation(query.Module)
		if !ok {
			return nil, ErrNotFound
		}
		if !can[view.Permission] {
			return nil, ErrForbidden
		}
		rows, err := s.store.Operations(ctx, query.Module, business.ID, outletIDs, (page-1)*25)
		if err != nil {
			return nil, err
		}
		more := len(rows) > 25
		if more {
			rows = rows[:25]
		}
		props := TransactionPage{"workspace": workspace, "title": view.Title, "module": query.Module, "columns": view.Columns, "rows": rows, "page": page, "hasNext": more}
		if query.Module == "shifts" || query.Module == "cash" {
			choices, err := s.store.RegisterChoices(ctx, business.ID, outletIDs)
			if err != nil {
				return nil, err
			}
			props["registers"] = choices
		}
		if query.Module == "adjustments" || query.Module == "transfers" {
			locations, items, err := s.store.StockChoices(ctx, business.ID, outletIDs)
			if err != nil {
				return nil, err
			}
			props["stockLocations"], props["stockItems"] = locations, items
		}
		if query.Module == "purchases" && len(outletIDs) > 0 {
			suppliers, err := s.store.Suppliers(ctx, business.ID, outletIDs)
			if err != nil {
				return nil, err
			}
			items, err := s.store.StockItems(ctx, business.ID, outletIDs)
			if err != nil {
				return nil, err
			}
			props["suppliers"], props["stockItems"] = suppliers, items
			props["purchaseOutlets"] = workspace["outlets"]
			if outlet, ok := workspace["outlet"].(models.Outlet); ok {
				props["purchaseOutlets"] = []models.Outlet{outlet}
			}
		}
		if query.Module == "receipts" {
			locations, _, err := s.store.StockChoices(ctx, business.ID, outletIDs)
			if err != nil {
				return nil, err
			}
			lines, err := s.store.ReceiptChoices(ctx, business.ID, outletIDs)
			if err != nil {
				return nil, err
			}
			props["stockLocations"], props["receiptLines"] = locations, lines
		}
		if query.Module == "transfer-receipts" {
			choices, err := s.store.TransferChoices(ctx, business.ID, outletIDs)
			if err != nil {
				return nil, err
			}
			props["receiptLines"] = choices
		}
		if query.Module == "refunds" || query.Module == "supplier-returns" {
			supplier := query.Module == "supplier-returns"
			choices, err := s.store.ReturnChoices(ctx, business.ID, outletIDs, supplier)
			if err != nil {
				return nil, err
			}
			props["returnLines"] = choices
			if can["refund.approve"] {
				tasks, err := s.store.ReturnTasks(ctx, business.ID, outletIDs, supplier)
				if err != nil {
					return nil, err
				}
				props["returnTasks"] = tasks
				if !supplier {
					registers, err := s.store.RegisterChoices(ctx, business.ID, outletIDs)
					if err != nil {
						return nil, err
					}
					props["registers"] = registers
				}
			}
			if supplier {
				locations, _, err := s.store.StockChoices(ctx, business.ID, outletIDs)
				if err != nil {
					return nil, err
				}
				props["stockLocations"] = locations
			}
		}
		return props, nil
	}
	if !can["sale.create"] && !can["report.view"] {
		return nil, ErrForbidden
	}
	store := s.store
	sales, err := store.Sales(ctx, business.ID, outletIDs, (page-1)*25)
	if err != nil {
		return nil, err
	}
	more := len(sales) > 25
	if more {
		sales = sales[:25]
	}
	props := TransactionPage{"workspace": workspace, "sales": sales, "page": page, "hasNext": more}
	if hasBusiness && can["sale.create"] && can["payment.capture"] {
		registers, err := s.store.RegisterChoices(ctx, business.ID, outletIDs)
		if err != nil {
			return nil, err
		}
		products, err := s.store.CheckoutProducts(ctx, business.ID, outletIDs)
		if err != nil {
			return nil, err
		}
		locations, _, err := s.store.StockChoices(ctx, business.ID, outletIDs)
		if err != nil {
			return nil, err
		}
		options := []repositories.CheckoutOption{}
		loaded := map[int64]bool{}
		for _, product := range products {
			if loaded[product.ID] {
				continue
			}
			choices, err := s.store.CheckoutOptions(ctx, product.ID)
			if err != nil {
				return nil, err
			}
			options = append(options, choices...)
			loaded[product.ID] = true
		}
		props["checkoutOptions"] = options
		props["checkoutCode"] = documentNumber(ctx, "POS")
		props["checkoutRegisters"], props["checkoutProducts"], props["checkoutLocations"] = registers, products, locations
	}
	if query.SaleID != 0 {
		for _, sale := range sales {
			if sale.ID != query.SaleID {
				continue
			}
			lines, err := store.SaleLines(ctx, sale.ID)
			if err != nil {
				return nil, err
			}
			payments, err := store.SalePayments(ctx, sale.ID)
			if err != nil {
				return nil, err
			}
			props["selected"] = sale
			props["lines"] = lines
			props["payments"] = payments
			return props, nil
		}
		return nil, ErrNotFound
	}
	return props, nil
}
