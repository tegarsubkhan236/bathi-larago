package services

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"app/models"
	"app/repositories"
)

type CheckoutInput struct {
	BusinessID int64  `json:"business_id"`
	Register   int64  `json:"register_id"`
	Shift      int64  `json:"shift_id"`
	Variant    int64  `json:"variant_id"`
	Code       string `json:"code"`
	Channel    string `json:"channel"`
	Quantity   string `json:"quantity"`
	Method     string `json:"method"`
	Tendered   string `json:"tendered"`
	Reference  string `json:"reference"`
	Options    string `json:"options"`
	Items      string `json:"items"`
}

func (s *transactionService) Checkout(ctx context.Context, user *models.User, input CheckoutInput) (TransactionNotice, error) {
	workspace, business, err := s.workspace(ctx, user, input.BusinessID)
	if err != nil {
		return TransactionNotice{}, err
	}
	can, _ := workspace["can"].(map[string]bool)
	if !can["sale.create"] || !can["payment.capture"] {
		return TransactionNotice{}, ErrForbidden
	}
	target := TransactionNotice{BusinessID: business.ID, Module: ""}
	code, ref := strings.TrimSpace(input.Code), strings.TrimSpace(input.Reference)
	if code == "" {
		code = documentNumber(ctx, "POS")
	}
	if input.Method != "CASH" {
		input.Tendered = ""
	}
	if code == "" || len([]rune(code)) > 80 || (input.Items == "" && (!orderQuantity.MatchString(input.Quantity) || strings.Trim(input.Quantity, "0.") == "")) ||
		!slices.Contains([]string{"WALK_IN", "DINE_IN", "TAKEAWAY", "DELIVERY"}, input.Channel) ||
		(input.Method != "CASH" && input.Method != "QRIS") ||
		(input.Method == "CASH" && !cashAmount.MatchString(input.Tendered)) || (input.Method == "QRIS" && (ref == "" || len([]rune(ref)) > 120)) {
		return target.withMessage("checkoutError", "Periksa nomor penjualan, jumlah, dan informasi pembayaran."), nil
	}
	outlets, err := s.store.RegisterOutlets(ctx, input.Register, business.ID)
	if err != nil {
		return TransactionNotice{}, err
	}
	if len(outlets) != 1 || !slices.Contains(workspaceOutletIDs(workspace), outlets[0]) {
		return TransactionNotice{}, ErrNotFound
	}
	var optionIDs []int64
	if input.Options != "" {
		if len(input.Options) > 2000 {
			return TransactionNotice{}, ErrBadInput
		}
		for _, raw := range strings.Split(input.Options, ",") {
			value, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || value < 1 {
				return TransactionNotice{}, ErrBadInput
			}
			optionIDs = append(optionIDs, value)
		}
	}
	var lines []repositories.CheckoutLine
	if input.Items != "" {
		if len(input.Items) > 30000 || json.Unmarshal([]byte(input.Items), &lines) != nil || len(lines) < 1 || len(lines) > 100 {
			return TransactionNotice{}, ErrBadInput
		}
		for _, line := range lines {
			if line.Variant <= 0 || !orderQuantity.MatchString(line.Quantity) || strings.Trim(line.Quantity, "0.") == "" || len(line.OptionIDs) > 100 {
				return target.withMessage("checkoutError", "Periksa produk dan jumlah di setiap baris."), nil
			}
		}
	}
	sale := repositories.Checkout{Lines: lines, OptionIDs: optionIDs, Division: business.ID, Outlet: outlets[0], Register: input.Register, Shift: input.Shift,
		Variant: input.Variant, User: user.ID, Code: code, Channel: input.Channel,
		Quantity: input.Quantity, Method: input.Method, Tendered: input.Tendered, Reference: ref}
	err = s.store.PostCheckout(ctx, sale)
	var short repositories.StockShortError
	if errors.As(err, &short) {
		return target.withMessage("checkoutError", "Penjualan ditolak: stok "+short.Item+" di "+short.Location+" tidak cukup. Tambah stok ke lokasi itu dulu."), nil
	}
	if errors.Is(err, repositories.ErrNoSalesLocation) {
		return target.withMessage("checkoutError", "Outlet ini belum punya lokasi stok default penjualan. Atur di Data master > Lokasi stok."), nil
	}
	if errors.Is(err, repositories.ErrCheckoutUnavailable) || repositories.IsDuplicate(err) {
		return target.withMessage("checkoutError", "Penjualan belum tersimpan. Periksa nomor, shift, harga aktif, stok, dan nominal pembayaran."), nil
	}
	if err != nil {
		return TransactionNotice{}, err
	}
	return target.withMessage("checkoutSuccess", "Penjualan "+code+" dan pembayaran berhasil dicatat."), nil
}
