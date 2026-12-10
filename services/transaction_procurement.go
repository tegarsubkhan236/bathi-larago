package services

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"app/models"
	"app/repositories"
)

var orderQuantity = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,4})?$`)

type ProcurementInput struct {
	BusinessID int64  `json:"business_id"`
	OutletID   int64  `json:"outlet_id"`
	SupplierID int64  `json:"supplier_id"`
	ItemID     int64  `json:"item_id"`
	LineID     int64  `json:"line_id"`
	LocationID int64  `json:"location_id"`
	Number     string `json:"number"`
	Quantity   string `json:"quantity"`
	Cost       string `json:"cost"`
	Items      string `json:"items"`
}

func (s *transactionService) Procurement(ctx context.Context, user *models.User, input ProcurementInput, receiving bool) (TransactionNotice, error) {
	workspace, business, err := s.workspace(ctx, user, input.BusinessID)
	if err != nil {
		return TransactionNotice{}, err
	}
	permission, module, qtyPattern := "purchase.manage", "purchases", orderQuantity
	if receiving {
		permission, module, qtyPattern = "receipt.manage", "receipts", stockQuantity
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can[permission] {
		return TransactionNotice{}, ErrForbidden
	}
	target := TransactionNotice{BusinessID: business.ID, Module: module}
	number := strings.TrimSpace(input.Number)
	if number == "" {
		prefix := "PO"
		if receiving {
			prefix = "GR"
		}
		number = documentNumber(ctx, prefix)
	}
	if number == "" || len([]rune(number)) > 80 || (receiving && input.Items == "" && (!qtyPattern.MatchString(input.Quantity) || strings.Trim(input.Quantity, "0.") == "")) {
		return target.withMessage("purchaseError", "Periksa nomor dokumen, jumlah, dan harga beli."), nil
	}
	outlet := input.OutletID
	if receiving {
		outlets, err := s.store.LocationOutlets(ctx, input.LocationID, business.ID)
		if err != nil {
			return TransactionNotice{}, err
		}
		if len(outlets) != 1 {
			return TransactionNotice{}, ErrNotFound
		}
		outlet = outlets[0]
	}
	if !slices.Contains(workspaceOutletIDs(workspace), outlet) {
		return TransactionNotice{}, ErrNotFound
	}
	if receiving {
		items, ok := documentItems(input.Items, repositories.DocumentItem{Item: input.LineID, Quantity: input.Quantity}, stockQuantity, false)
		if !ok {
			return target.withMessage("purchaseError", "Periksa barang dan jumlah setiap baris penerimaan."), nil
		}
		err = s.store.ReceivePurchase(ctx, business.ID, outlet, user.ID, input.LocationID, number, items)
	} else {
		items, ok := documentItems(input.Items, repositories.DocumentItem{Item: input.ItemID, Quantity: input.Quantity, Cost: input.Cost}, orderQuantity, true)
		if !ok {
			return target.withMessage("purchaseError", "Periksa barang, jumlah, dan harga setiap baris. Pilih setiap barang satu kali."), nil
		}
		err = s.store.CreatePurchase(ctx, business.ID, outlet, user.ID, input.SupplierID, number, items)
	}
	if repositories.IsDuplicate(err) {
		err = repositories.ErrPurchaseUnavailable
	}
	if errors.Is(err, repositories.ErrPurchaseUnavailable) {
		return target.withMessage("purchaseError", "Periksa nomor dokumen, lokasi, dan sisa jumlah pada pesanan."), nil
	}
	if err != nil {
		return TransactionNotice{}, err
	}
	return target.withMessage("purchaseSuccess", "Dokumen "+number+" berhasil disimpan."), nil
}
