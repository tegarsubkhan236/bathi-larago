package repositories

import (
	"context"
	"errors"
	"strings"

	"github.com/go-sql-driver/mysql"
	"go.laravel.com/db"
)

type Transactions interface {
	Sales(context.Context, int64, []int64, int64, int64) ([]Sale, error)
	Sale(context.Context, int64, []int64, int64) (*Sale, error)
	SaleLines(context.Context, int64) ([]SaleLine, error)
	SalePayments(context.Context, int64) ([]SalePayment, error)
	Operation(string) (OperationView, bool)
	Operations(context.Context, string, int64, []int64, int64) ([]OperationRow, error)
	StockBalances(context.Context, StockReportFilter) ([]Operation, error)
	StockMovements(context.Context, StockReportFilter) ([]Operation, error)
	StockReportLocations(context.Context, int64, []int64) ([]StockChoice, error)
	RegisterChoices(context.Context, int64, []int64) ([]RegisterChoice, error)
	StockChoices(context.Context, int64, []int64) ([]StockChoice, []StockChoice, error)
	ReceiptChoices(context.Context, int64, []int64) ([]ReceiptChoice, error)
	TransferChoices(context.Context, int64, []int64) ([]ReceiptChoice, error)
	ReturnChoices(context.Context, int64, []int64, bool) ([]ReturnChoice, error)
	ReturnTasks(context.Context, int64, []int64, bool) ([]ReturnTask, error)
	CheckoutProducts(context.Context, int64, []int64) ([]CheckoutProduct, error)
	CheckoutOptions(context.Context, int64) ([]CheckoutOption, error)
	Suppliers(context.Context, int64, []int64) ([]StockChoice, error)
	StockItems(context.Context, int64, []int64) ([]StockChoice, error)
	RegisterOutlets(context.Context, int64, int64) ([]int64, error)
	LocationOutlets(context.Context, int64, int64) ([]int64, error)
	TransferDestinations(context.Context, int64, int64) ([]int64, error)
	ReturnLineOutlets(context.Context, int64, int64, bool) ([]int64, error)
	ReturnOutlets(context.Context, int64, int64, bool) ([]int64, error)
	WriteCashShift(context.Context, int64, int64, int64, int64, int64, string, string, string) error
	PostStockCount(context.Context, int64, int64, int64, int64, string, []DocumentItem) error
	SendTransfer(context.Context, int64, int64, int64, string, []DocumentItem) error
	ReceiveTransfer(context.Context, int64, int64, string, []DocumentItem) error
	CreatePurchase(context.Context, int64, int64, int64, int64, string, []DocumentItem) error
	ReceivePurchase(context.Context, int64, int64, int64, int64, string, []DocumentItem) error
	PostCheckout(context.Context, Checkout) error
	RequestReturn(context.Context, ReturnRequest) error
	PostReturnAction(context.Context, ReturnAction) error
}

type TransactionsDB struct{ SalesDB }

func (d TransactionsDB) Sales(c context.Context, b int64, o []int64, limit, offset int64) ([]Sale, error) {
	return d.List(c, b, o, limit, offset)
}
func (d TransactionsDB) Sale(c context.Context, b int64, o []int64, id int64) (*Sale, error) {
	return d.Find(c, b, o, id)
}
func (d TransactionsDB) SaleLines(c context.Context, id int64) ([]SaleLine, error) {
	return d.Lines(c, id)
}
func (d TransactionsDB) SalePayments(c context.Context, id int64) ([]SalePayment, error) {
	return d.Payments(c, id)
}
func (TransactionsDB) Operation(module string) (OperationView, bool) {
	v, ok := OperationViews[module]
	return v, ok
}
func (TransactionsDB) Operations(c context.Context, m string, b int64, o []int64, p int64) ([]OperationRow, error) {
	view, ok := OperationViews[m]
	if !ok {
		return nil, errors.New("unknown operation module: " + m)
	}
	return view.List(c, b, o, p)
}
func outletScope(alias string, division int64, outlets []int64) (string, []any) {
	args := []any{division}
	for _, outlet := range outlets {
		args = append(args, outlet)
	}
	return alias + ".division_id=? AND " + alias + ".outlet_id IN (" + strings.TrimSuffix(strings.Repeat("?,", len(outlets)), ",") + ")", args
}
func (TransactionsDB) Suppliers(ctx context.Context, division int64, outlets []int64) ([]StockChoice, error) {
	if len(outlets) == 0 {
		return []StockChoice{}, nil
	}
	scope, args := outletScope("s", division, outlets)
	return db.Select[StockChoice](ctx, "SELECT s.id,s.outlet_id,s.name FROM ms_suppliers s WHERE s.active=1 AND "+scope+" ORDER BY s.name,s.id", args...)
}
func (TransactionsDB) StockItems(ctx context.Context, division int64, outlets []int64) ([]StockChoice, error) {
	if len(outlets) == 0 {
		return []StockChoice{}, nil
	}
	scope, args := outletScope("i", division, outlets)
	return db.Select[StockChoice](ctx, "SELECT i.id,i.outlet_id,CONCAT(i.name,' (',i.base_unit_code,')') AS name,"+stockPickerFields+" FROM ms_stock_items i WHERE i.active=1 AND "+scope+" ORDER BY name,i.id", args...)
}
func (TransactionsDB) RegisterOutlets(ctx context.Context, id, division int64) ([]int64, error) {
	return db.Select[int64](ctx, "SELECT outlet_id FROM ms_cash_registers WHERE id=? AND division_id=?", id, division)
}
func (TransactionsDB) LocationOutlets(ctx context.Context, id, division int64) ([]int64, error) {
	return db.Select[int64](ctx, "SELECT outlet_id FROM ms_stock_locations WHERE id=? AND division_id=?", id, division)
}
func (TransactionsDB) TransferDestinations(ctx context.Context, id, division int64) ([]int64, error) {
	return db.Select[int64](ctx, `SELECT t.to_location_id FROM tr_stock_transfer_lines l JOIN tr_stock_transfers t ON t.id=l.transfer_id
   WHERE l.id=? AND t.division_id=?`, id, division)
}
func (TransactionsDB) ReturnLineOutlets(ctx context.Context, id, division int64, supplier bool) ([]int64, error) {
	if supplier {
		return db.Select[int64](ctx, `SELECT p.outlet_id FROM tr_goods_receipt_lines l JOIN tr_goods_receipts g ON g.id=l.receipt_id
 JOIN tr_purchase_orders p ON p.id=g.po_id WHERE l.id=? AND p.division_id=?`, id, division)
	}
	return db.Select[int64](ctx, `SELECT s.outlet_id FROM tr_sales_order_lines l JOIN tr_sales_orders s ON s.id=l.order_id WHERE l.id=? AND s.division_id=?`, id, division)
}
func (TransactionsDB) ReturnOutlets(ctx context.Context, id, division int64, supplier bool) ([]int64, error) {
	source := " JOIN tr_sales_orders p ON p.id=f.order_id"
	if supplier {
		source = " JOIN tr_purchase_orders p ON p.id=f.purchase_order_id"
	}
	return db.Select[int64](ctx, "SELECT p.outlet_id FROM tr_refunds f"+source+" WHERE f.id=? AND p.division_id=?", id, division)
}
func (TransactionsDB) PostCheckout(c context.Context, input Checkout) error { return input.Post(c) }
func (TransactionsDB) RequestReturn(c context.Context, input ReturnRequest) error {
	return input.Store(c)
}
func (TransactionsDB) PostReturnAction(c context.Context, input ReturnAction) error {
	return input.Post(c)
}

func IsDuplicate(err error) bool {
	var duplicate *mysql.MySQLError
	return errors.As(err, &duplicate) && duplicate.Number == 1062
}
