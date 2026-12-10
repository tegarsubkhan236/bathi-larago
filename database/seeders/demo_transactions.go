package seeders

import (
	"fmt"
	"strconv"

	"app/repositories"
)

func (s *posSeed) transactions(division seededDivision) error {
	for index, branch := range division.branches {
		if err := s.branchTransactions(division, branch, index); err != nil {
			return fmt.Errorf("%s: %w", branch.code, err)
		}
	}
	if err := s.transfer(division, 0, 1, "3"); err != nil {
		return err
	}
	if err := s.transfer(division, 1, 2, "4"); err != nil {
		return err
	}

	return nil
}

func (s *posSeed) branchTransactions(division seededDivision, branch seededBranch, index int) error {
	store := repositories.TransactionsDB{}
	product := branch.products[index]
	if err := store.PostStockCount(s.ctx, division.id, branch.outlet, branch.warehouse, branch.cashier,
		"Stok opname gudang: satu unit tercatat ganda", []repositories.DocumentItem{{Item: product.stock, Quantity: "19"}}); err != nil {
		return fmt.Errorf("stock count: %w", err)
	}
	if err := s.purchase(division, branch, product, index); err != nil {
		return fmt.Errorf("purchase: %w", err)
	}
	if err := store.WriteCashShift(s.ctx, branch.register, 0, division.id, branch.outlet, branch.cashier, "open", "200000", ""); err != nil {
		return fmt.Errorf("open cashier shift: %w", err)
	}
	shift := s.lookup("SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", branch.register)
	if s.err != nil {
		return s.err
	}
	if err := store.WriteCashShift(s.ctx, branch.register, shift, division.id, branch.outlet, branch.cashier, "CASH_IN", "50000", "Tambahan uang pecahan untuk kembalian"); err != nil {
		return fmt.Errorf("cash in: %w", err)
	}
	if err := store.WriteCashShift(s.ctx, branch.register, shift, division.id, branch.outlet, branch.cashier, "CASH_OUT", "30000", "Pembelian perlengkapan kebersihan"); err != nil {
		return fmt.Errorf("cash out: %w", err)
	}

	method, tendered, reference := "QRIS", "", branch.code+"-QR-001"
	if index == 0 {
		method, tendered, reference = "CASH", "1000000", ""
	}
	line := repositories.CheckoutLine{Variant: product.variant, Quantity: "2"}
	if product.modifier != 0 {
		line.OptionIDs = []int64{product.modifier}
	}
	checkout := repositories.Checkout{
		Division: division.id, Outlet: branch.outlet, Register: branch.register, Shift: shift, Location: branch.floor,
		User: branch.cashier, Code: branch.code + "-STRUK-001", Channel: division.channel(),
		Method: method, Tendered: tendered, Reference: reference,
		Lines: []repositories.CheckoutLine{line, {Variant: branch.products[index+3].variant, Quantity: "1"}},
	}
	if err := checkout.Post(s.ctx); err != nil {
		return fmt.Errorf("checkout %s: %w", checkout.Code, err)
	}
	if err := s.customerReturn(division, branch, checkout.Code, checkout.Method, shift, index > 0); err != nil {
		return fmt.Errorf("customer return: %w", err)
	}
	if index == 2 {
		return store.WriteCashShift(s.ctx, branch.register, shift, division.id, branch.outlet, branch.cashier, "close", "220000", "")
	}
	return nil
}

func (s *posSeed) purchase(division seededDivision, branch seededBranch, product seededProduct, index int) error {
	store := repositories.TransactionsDB{}
	number := branch.code + "-PO-001"
	if err := store.CreatePurchase(s.ctx, division.id, branch.outlet, branch.cashier, branch.suppliers[index%len(branch.suppliers)], number,
		[]repositories.DocumentItem{{Item: product.stock, Quantity: "12", Cost: strconv.FormatInt(product.cost, 10)}}); err != nil {
		return err
	}
	line := s.lookup("SELECT l.id FROM tr_purchase_order_lines l JOIN tr_purchase_orders p ON p.id=l.po_id WHERE p.division_id=? AND p.outlet_id=? AND p.po_number=?", division.id, branch.outlet, number)
	if s.err != nil {
		return s.err
	}
	quantity := "12"
	if index == 0 {
		quantity = "10"
	}
	receipt := branch.code + "-GR-001"
	if err := store.ReceivePurchase(s.ctx, division.id, branch.outlet, branch.cashier, branch.warehouse, receipt,
		[]repositories.DocumentItem{{Item: line, Quantity: quantity}}); err != nil {
		return err
	}
	detail := s.lookup("SELECT l.id FROM tr_goods_receipt_lines l JOIN tr_goods_receipts g ON g.id=l.receipt_id WHERE g.receipt_no=?", receipt)
	if s.err != nil {
		return s.err
	}
	request := repositories.ReturnRequest{
		Division: division.id, Outlet: branch.outlet, Location: branch.warehouse, User: branch.cashier,
		Number: branch.code + "-RPS-001", Reason: "Kemasan penyok saat diterima", ReasonCode: "DAMAGED", Supplier: true,
		Items: []repositories.DocumentItem{{Item: detail, Quantity: "1"}},
	}
	if err := request.Store(s.ctx); err != nil {
		return err
	}
	if index == 0 {
		return nil
	}
	id := s.lookup("SELECT id FROM tr_refunds WHERE external_reference=?", request.Number)
	if s.err != nil {
		return s.err
	}
	action := repositories.ReturnAction{Division: division.id, Outlet: branch.outlet, ID: id, Supplier: true, Action: "approve"}
	if err := action.Post(s.ctx); err != nil || index == 2 {
		return err
	}
	action.Action, action.Evidence = "ship", branch.code+"-SJ-RET-001"
	if err := action.Post(s.ctx); err != nil {
		return err
	}
	action.Action, action.Settlement = "settle", "CREDIT"
	return action.Post(s.ctx)
}

func (s *posSeed) customerReturn(division seededDivision, branch seededBranch, sale, method string, shift int64, complete bool) error {
	line := s.lookup("SELECT l.id FROM tr_sales_order_lines l JOIN tr_sales_orders o ON o.id=l.order_id WHERE o.division_id=? AND o.outlet_id=? AND o.order_code=? AND l.line_no=1", division.id, branch.outlet, sale)
	if s.err != nil {
		return s.err
	}
	request := repositories.ReturnRequest{
		Division: division.id, Outlet: branch.outlet, User: branch.cashier,
		Number: branch.code + "-RPL-001", Reason: "Pelanggan membatalkan satu barang dari pesanan",
		Items: []repositories.DocumentItem{{Item: line, Quantity: "1"}},
	}
	if err := request.Store(s.ctx); err != nil || !complete {
		return err
	}
	id := s.lookup("SELECT id FROM tr_refunds WHERE external_reference=?", request.Number)
	if s.err != nil {
		return s.err
	}
	action := repositories.ReturnAction{Division: division.id, Outlet: branch.outlet, ID: id, Action: "approve"}
	if err := action.Post(s.ctx); err != nil {
		return err
	}
	action.Action, action.Shift, action.Method, action.Restock = "complete", shift, method, division.definition.code != "FNB"
	return action.Post(s.ctx)
}

func (s *posSeed) transfer(division seededDivision, originIndex, destinationIndex int, received string) error {
	store := repositories.TransactionsDB{}
	origin, destination := division.branches[originIndex], division.branches[destinationIndex]
	number := origin.code + "-TR-001"
	if err := store.SendTransfer(s.ctx, division.id, origin.warehouse, destination.warehouse, number,
		[]repositories.DocumentItem{{Item: origin.products[originIndex].stock, Quantity: "4"}}); err != nil {
		return fmt.Errorf("send %s: %w", number, err)
	}
	line := s.lookup("SELECT l.id FROM tr_stock_transfer_lines l JOIN tr_stock_transfers t ON t.id=l.transfer_id WHERE t.division_id=? AND t.transfer_no=?", division.id, number)
	if s.err != nil {
		return s.err
	}
	return store.ReceiveTransfer(s.ctx, division.id, destination.warehouse, destination.code+"-TRR-001",
		[]repositories.DocumentItem{{Item: line, Quantity: received}})
}
