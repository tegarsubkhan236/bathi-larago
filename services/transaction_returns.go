package services

import (
	"context"
	"errors"
	"slices"
	"strings"

	"app/models"
	"app/repositories"
)

type ReturnInput struct {
	BusinessID int64  `json:"business_id"`
	Line       int64  `json:"line_id"`
	Location   int64  `json:"location_id"`
	Number     string `json:"number"`
	Quantity   string `json:"quantity"`
	Reason     string `json:"reason"`
	ReasonCode string `json:"reason_code"`
	Items      string `json:"items"`
}

func (s *transactionService) RequestReturn(ctx context.Context, user *models.User, input ReturnInput, supplier bool) (TransactionNotice, error) {
	workspace, business, err := s.workspace(ctx, user, input.BusinessID)
	if err != nil {
		return TransactionNotice{}, err
	}
	permission, module := "refund.create", "refunds"
	if supplier {
		permission, module = "purchase.manage", "supplier-returns"
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can[permission] {
		return TransactionNotice{}, ErrForbidden
	}
	target := TransactionNotice{BusinessID: business.ID, Module: module}
	number, reason := strings.TrimSpace(input.Number), strings.TrimSpace(input.Reason)
	if number == "" {
		prefix := "RET"
		if supplier {
			prefix = "RPS"
		}
		number = documentNumber(ctx, prefix)
	}
	items, valid := documentItems(input.Items, repositories.DocumentItem{Item: input.Line, Quantity: input.Quantity}, orderQuantity, false)
	if !valid || len([]rune(number)) > 100 || reason == "" || len([]rune(reason)) > 500 ||
		(supplier && !slices.Contains([]string{"EXPIRED", "DAMAGED", "OTHER"}, input.ReasonCode)) {
		return target.withMessage("returnError", "Periksa referensi, jumlah, dan alasan retur."), nil
	}
	outlets, err := s.store.ReturnLineOutlets(ctx, items[0].Item, business.ID, supplier)
	if err != nil {
		return TransactionNotice{}, err
	}
	if len(outlets) != 1 || !slices.Contains(workspaceOutletIDs(workspace), outlets[0]) {
		return TransactionNotice{}, ErrNotFound
	}
	request := repositories.ReturnRequest{Division: business.ID, Outlet: outlets[0], Items: items, Location: input.Location, User: user.ID,
		Number: number, Reason: reason, ReasonCode: input.ReasonCode, Supplier: supplier}
	err = s.store.RequestReturn(ctx, request)
	if errors.Is(err, repositories.ErrPurchaseUnavailable) || repositories.IsDuplicate(err) {
		return target.withMessage("returnError", "Periksa referensi, lokasi, dan sisa jumlah yang dapat diretur."), nil
	}
	if err != nil {
		return TransactionNotice{}, err
	}
	return target.withMessage("returnSuccess", "Pengajuan retur "+number+" berhasil dicatat."), nil
}

type ReturnActionInput struct {
	BusinessID int64  `json:"business_id"`
	ReturnID   int64  `json:"return_id"`
	Shift      int64  `json:"shift_id"`
	Restock    string `json:"restock"`
	Module     string `json:"module"`
	Action     string `json:"action"`
	Evidence   string `json:"evidence"`
	Settlement string `json:"settlement"`
	Method     string `json:"method"`
}

func (s *transactionService) UpdateReturn(ctx context.Context, user *models.User, input ReturnActionInput) (TransactionNotice, error) {
	workspace, business, err := s.workspace(ctx, user, input.BusinessID)
	if err != nil {
		return TransactionNotice{}, err
	}
	supplier := input.Module == "supplier-returns"
	if !supplier && input.Module != "refunds" {
		return TransactionNotice{}, ErrNotFound
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can["refund.approve"] || (supplier && !can["purchase.manage"]) {
		return TransactionNotice{}, ErrForbidden
	}
	target := TransactionNotice{BusinessID: business.ID, Module: input.Module}
	evidence := strings.TrimSpace(input.Evidence)
	if input.Method == "" {
		input.Method = "CASH"
	}
	if ((input.Action == "ship" || input.Action == "destroy") && (evidence == "" || len([]rune(evidence)) > 255)) ||
		(input.Action == "complete" && (!slices.Contains([]string{"CASH", "QRIS"}, input.Method) || (input.Method == "QRIS" && evidence == "") || len([]rune(evidence)) > 255)) ||
		(input.Action == "settle" && !slices.Contains([]string{"CASH", "CREDIT", "REPLACEMENT"}, input.Settlement)) {
		return target.withMessage("returnError", "Periksa bukti tindakan dan jenis penyelesaian."), nil
	}
	outlets, err := s.store.ReturnOutlets(ctx, input.ReturnID, business.ID, supplier)
	if err != nil {
		return TransactionNotice{}, err
	}
	if len(outlets) != 1 || !slices.Contains(workspaceOutletIDs(workspace), outlets[0]) {
		return TransactionNotice{}, ErrNotFound
	}
	action := repositories.ReturnAction{Division: business.ID, Outlet: outlets[0], ID: input.ReturnID, Shift: input.Shift,
		Supplier: supplier, Restock: input.Restock == "1", Action: input.Action, Evidence: evidence, Settlement: input.Settlement, Method: input.Method}
	err = s.store.PostReturnAction(ctx, action)
	if errors.Is(err, repositories.ErrPurchaseUnavailable) {
		return target.withMessage("returnError", "Tindakan belum tersimpan. Periksa status, stok, atau shift kasir."), nil
	}
	if err != nil {
		return TransactionNotice{}, err
	}
	return target.withMessage("returnSuccess", "Status retur berhasil diperbarui."), nil
}
