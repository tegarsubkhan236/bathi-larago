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

var cashAmount = regexp.MustCompile(`^[0-9]{1,16}(\.[0-9]{1,2})?$`)

type CashInput struct {
	BusinessID int64  `json:"business_id"`
	RegisterID int64  `json:"register_id"`
	ShiftID    int64  `json:"shift_id"`
	Action     string `json:"action"`
	Amount     string `json:"amount"`
	Reason     string `json:"reason"`
}

func (s *transactionService) Cash(ctx context.Context, user *models.User, input CashInput) (TransactionNotice, error) {
	workspace, business, err := s.workspace(ctx, user, input.BusinessID)
	if err != nil {
		return TransactionNotice{}, err
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can["shift.manage"] {
		return TransactionNotice{}, ErrForbidden
	}
	module := "shifts"
	movement := input.Action == "CASH_IN" || input.Action == "CASH_OUT"
	if movement {
		module = "cash"
	}
	target := TransactionNotice{BusinessID: business.ID, Module: module}
	reason := strings.TrimSpace(input.Reason)
	if !cashAmount.MatchString(input.Amount) || (movement && (strings.Trim(input.Amount, "0.") == "" || reason == "" || len([]rune(reason)) > 255)) ||
		(!movement && input.Action != "open" && input.Action != "close") {
		return target.withMessage("cashError", "Periksa nominal dan alasan transaksi."), nil
	}
	registers, err := s.store.RegisterOutlets(ctx, input.RegisterID, business.ID)
	if err != nil {
		return TransactionNotice{}, err
	}
	if len(registers) != 1 || !slices.Contains(workspaceOutletIDs(workspace), registers[0]) {
		return TransactionNotice{}, ErrNotFound
	}
	err = s.store.WriteCashShift(ctx, input.RegisterID, input.ShiftID, business.ID, registers[0], user.ID, input.Action, input.Amount, reason)
	if errors.Is(err, repositories.ErrShiftUnavailable) {
		return target.withMessage("cashError", "Status shift berubah. Pilih mesin kas dan coba lagi."), nil
	}
	if err != nil {
		return TransactionNotice{}, err
	}
	return target.withMessage("cashSuccess", "Catatan kas berhasil disimpan."), nil
}
