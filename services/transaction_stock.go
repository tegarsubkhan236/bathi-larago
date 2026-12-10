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

var stockQuantity = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,6})?$`)

type StockCountInput struct {
	BusinessID int64  `json:"business_id"`
	LocationID int64  `json:"location_id"`
	ItemID     int64  `json:"item_id"`
	Actual     string `json:"actual"`
	Note       string `json:"note"`
	Items      string `json:"items"`
}

func (s *transactionService) StockCount(ctx context.Context, user *models.User, input StockCountInput) (TransactionNotice, error) {
	workspace, business, err := s.workspace(ctx, user, input.BusinessID)
	if err != nil {
		return TransactionNotice{}, err
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can["stock.adjust"] {
		return TransactionNotice{}, ErrForbidden
	}
	target := TransactionNotice{BusinessID: business.ID, Module: "adjustments"}
	note := strings.TrimSpace(input.Note)
	items, valid := parseDocumentItems(input.Items, repositories.DocumentItem{Item: input.ItemID, Quantity: input.Actual}, stockQuantity, false, true)
	if !valid || len([]rune(note)) > 500 {
		return target.withMessage("stockError", "Periksa jumlah fisik dan catatan."), nil
	}
	outlets, err := s.store.LocationOutlets(ctx, input.LocationID, business.ID)
	if err != nil {
		return TransactionNotice{}, err
	}
	if len(outlets) != 1 || !slices.Contains(workspaceOutletIDs(workspace), outlets[0]) {
		return TransactionNotice{}, ErrNotFound
	}
	err = s.store.PostStockCount(ctx, business.ID, outlets[0], input.LocationID, user.ID, note, items)
	if errors.Is(err, repositories.ErrStockLocationUnavailable) {
		return target.withMessage("stockError", "Barang atau lokasi stok tidak tersedia di outlet ini."), nil
	}
	if err != nil {
		return TransactionNotice{}, err
	}
	return target.withMessage("stockSuccess", "Hasil opname disimpan dan saldo stok diperbarui."), nil
}
