package services

import (
	"context"
	"errors"
	"slices"
	"strings"

	"app/models"
	"app/repositories"
)

type TransferInput struct {
	BusinessID int64  `json:"business_id"`
	From       int64  `json:"from"`
	To         int64  `json:"to"`
	ItemID     int64  `json:"item_id"`
	LineID     int64  `json:"line_id"`
	Number     string `json:"number"`
	Quantity   string `json:"quantity"`
	Items      string `json:"items"`
}

func (s *transactionService) Transfer(ctx context.Context, user *models.User, input TransferInput, receiving bool) (TransactionNotice, error) {
	workspace, business, err := s.workspace(ctx, user, input.BusinessID)
	if err != nil {
		return TransactionNotice{}, err
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can["transfer.manage"] {
		return TransactionNotice{}, ErrForbidden
	}
	module := "transfers"
	if receiving {
		module = "transfer-receipts"
	}
	target := TransactionNotice{BusinessID: business.ID, Module: module}
	number := strings.TrimSpace(input.Number)
	if number == "" {
		prefix := "TR"
		if receiving {
			prefix = "TRR"
		}
		number = documentNumber(ctx, prefix)
	}
	if number == "" || len([]rune(number)) > 80 || (receiving && input.Items == "" && (!stockQuantity.MatchString(input.Quantity) || strings.Trim(input.Quantity, "0.") == "")) || (!receiving && input.From == input.To) {
		return target.withMessage("transferError", "Periksa nomor dokumen, lokasi, dan jumlah."), nil
	}
	var receiptItems []repositories.DocumentItem
	if receiving {
		var valid bool
		receiptItems, valid = documentItems(input.Items, repositories.DocumentItem{Item: input.LineID, Quantity: input.Quantity}, stockQuantity, false)
		if !valid {
			return target.withMessage("transferError", "Periksa barang dan jumlah setiap baris penerimaan."), nil
		}
		rows, err := s.store.TransferDestinations(ctx, receiptItems[0].Item, business.ID)
		if err != nil {
			return TransactionNotice{}, err
		}
		if len(rows) != 1 {
			return TransactionNotice{}, ErrNotFound
		}
		input.To = rows[0]
	}
	locationIDs := []int64{input.To}
	if !receiving {
		locationIDs = append(locationIDs, input.From)
	}
	allowed := workspaceOutletIDs(workspace)
	for _, location := range locationIDs {
		outlets, err := s.store.LocationOutlets(ctx, location, business.ID)
		if err != nil {
			return TransactionNotice{}, err
		}
		if len(outlets) != 1 || !slices.Contains(allowed, outlets[0]) {
			return TransactionNotice{}, ErrNotFound
		}
	}
	if receiving {
		err = s.store.ReceiveTransfer(ctx, business.ID, input.To, number, receiptItems)
	} else {
		items, ok := documentItems(input.Items, repositories.DocumentItem{Item: input.ItemID, Quantity: input.Quantity}, stockQuantity, false)
		if !ok {
			return target.withMessage("transferError", "Periksa barang dan jumlah setiap baris. Pilih setiap barang satu kali."), nil
		}
		err = s.store.SendTransfer(ctx, business.ID, input.From, input.To, number, items)
	}
	if errors.Is(err, repositories.ErrTransferItemUnmatched) {
		return target.withMessage("transferError", "Outlet tujuan belum memiliki barang dengan kode dan satuan dasar yang sama."), nil
	}
	if errors.Is(err, repositories.ErrStockLocationUnavailable) || repositories.IsDuplicate(err) {
		return target.withMessage("transferError", "Periksa nomor dokumen, saldo asal, atau sisa jumlah transfer."), nil
	}
	if err != nil {
		return TransactionNotice{}, err
	}
	return target.withMessage("transferSuccess", "Dokumen "+number+" berhasil dicatat."), nil
}
