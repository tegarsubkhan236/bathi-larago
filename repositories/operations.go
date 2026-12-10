package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

type Operation struct {
	Reference string `json:"reference"`
	Subject   string `json:"subject"`
	Detail    string `json:"detail"`
	Status    string `json:"status"`
}

// OperationColumn describes one table column; Kind drives formatting (money, number, time, status).
type OperationColumn struct {
	Label string `json:"label"`
	Kind  string `json:"kind,omitempty"`
}

// OperationRow holds cell values in the same order as its view's columns.
type OperationRow struct {
	Cells []*string `json:"cells"`
}

type OperationView struct {
	Title      string
	Permission string
	Columns    []OperationColumn
	Cells      []string
	Source     string
	Scope      string
	Order      string
}

const expectedCash = `(s.opening_cash
 + COALESCE((SELECT SUM(p.amount) FROM tr_payments p WHERE p.cashier_shift_id=s.id AND p.method_code='CASH'),0)
 - COALESCE((SELECT SUM(l.amount) FROM tr_refunds f JOIN tr_refund_lines l ON l.refund_id=f.id
   WHERE f.cashier_shift_id=s.id AND f.refund_kind='CUSTOMER' AND f.status='COMPLETED' AND f.method_code='CASH'),0)
 + COALESCE((SELECT SUM(CASE WHEN m.movement_type='CASH_IN' THEN m.amount ELSE -m.amount END)
   FROM tr_cashier_cash_movements m WHERE m.cashier_shift_id=s.id),0))`

func formattedTime(column string) string { return "DATE_FORMAT(" + column + ",'%d/%m/%Y %H:%i')" }

func textColumn(label string) OperationColumn   { return OperationColumn{Label: label} }
func moneyColumn(label string) OperationColumn  { return OperationColumn{Label: label, Kind: "money"} }
func numberColumn(label string) OperationColumn { return OperationColumn{Label: label, Kind: "number"} }
func timeColumn(label string) OperationColumn   { return OperationColumn{Label: label, Kind: "time"} }
func statusColumn(label string) OperationColumn { return OperationColumn{Label: label, Kind: "status"} }

const refundTotal = "COALESCE((SELECT SUM(l.amount) FROM tr_refund_lines l WHERE l.refund_id=f.id),0)"

var OperationViews = map[string]OperationView{
	"payments": {"Pembayaran", "payment.capture",
		[]OperationColumn{textColumn("Pesanan"), textColumn("Outlet"), timeColumn("Waktu"), statusColumn("Metode"), moneyColumn("Jumlah")},
		[]string{"COALESCE(s.invoice_number,s.order_code)", "o.name", formattedTime("p.paid_at"), "p.method_code", "p.amount"},
		"tr_payments p JOIN tr_sales_orders s ON s.id=p.order_id JOIN ms_outlets o ON o.id=s.outlet_id", "s", "p.id"},
	"transfer-receipts": {"Penerimaan transfer", "transfer.manage",
		[]OperationColumn{textColumn("No. penerimaan"), textColumn("No. transfer"), textColumn("Lokasi tujuan"), timeColumn("Waktu")},
		[]string{"r.receipt_no", "t.transfer_no", "x.name", formattedTime("r.received_at")},
		"tr_stock_transfer_receipts r JOIN tr_stock_transfers t ON t.id=r.transfer_id JOIN ms_stock_locations x ON x.id=t.to_location_id", "x", "r.id"},
	"shifts": {"Shift kasir", "shift.manage",
		[]OperationColumn{textColumn("Mesin kas"), textColumn("Outlet"), timeColumn("Dibuka"), statusColumn("Status"), moneyColumn("Modal awal"), moneyColumn("Kas seharusnya"), moneyColumn("Kas fisik"), moneyColumn("Selisih")},
		[]string{"r.name", "o.name", formattedTime("s.opened_at"), "s.status", "s.opening_cash", expectedCash, "s.counted_cash", "s.counted_cash-" + expectedCash},
		"tr_cashier_shifts s JOIN ms_cash_registers r ON r.id=s.cash_register_id JOIN ms_outlets o ON o.id=r.outlet_id", "r", "s.id"},
	"cash": {"Arus kas", "shift.manage",
		[]OperationColumn{textColumn("Mesin kas"), textColumn("Alasan"), timeColumn("Waktu"), statusColumn("Jenis"), moneyColumn("Jumlah")},
		[]string{"r.name", "m.reason", formattedTime("m.moved_at"), "m.movement_type", "m.amount"},
		"tr_cashier_cash_movements m JOIN tr_cashier_shifts s ON s.id=m.cashier_shift_id JOIN ms_cash_registers r ON r.id=s.cash_register_id", "r", "m.id"},
	"refunds": {"Retur pelanggan", "refund.create",
		[]OperationColumn{textColumn("Pesanan"), textColumn("Alasan"), statusColumn("Status"), moneyColumn("Jumlah")},
		[]string{"s.order_code", "COALESCE(f.reason,f.return_reason_code,'')", "f.status", refundTotal},
		"tr_refunds f JOIN tr_sales_orders s ON s.id=f.order_id", "s", "f.id"},
	"supplier-returns": {"Retur pemasok", "purchase.manage",
		[]OperationColumn{textColumn("No. PO"), textColumn("Alasan"), statusColumn("Status"), moneyColumn("Jumlah")},
		[]string{"p.po_number", "COALESCE(f.reason,f.return_reason_code,'')", "f.status", refundTotal},
		"tr_refunds f JOIN tr_purchase_orders p ON p.id=f.purchase_order_id", "p", "f.id"},
	"purchases": {"Pesanan pembelian", "purchase.manage",
		[]OperationColumn{textColumn("No. PO"), textColumn("Pemasok"), timeColumn("Dipesan"), statusColumn("Status"), numberColumn("Baris barang")},
		[]string{"p.po_number", "s.name", formattedTime("p.ordered_at"), "p.status", "(SELECT COUNT(*) FROM tr_purchase_order_lines l WHERE l.po_id=p.id)"},
		"tr_purchase_orders p JOIN ms_suppliers s ON s.id=p.supplier_id", "p", "p.id"},
	"receipts": {"Penerimaan barang", "receipt.manage",
		[]OperationColumn{textColumn("No. penerimaan"), textColumn("No. PO"), textColumn("Lokasi"), timeColumn("Waktu")},
		[]string{"g.receipt_no", "p.po_number", "x.name", formattedTime("g.received_at")},
		"tr_goods_receipts g JOIN tr_purchase_orders p ON p.id=g.po_id JOIN ms_stock_locations x ON x.id=g.location_id", "p", "g.id"},
	"transfers": {"Transfer stok", "transfer.manage",
		[]OperationColumn{textColumn("No. transfer"), textColumn("Dari"), textColumn("Ke"), timeColumn("Diajukan"), statusColumn("Status"), numberColumn("Penerimaan")},
		[]string{"t.transfer_no", "a.name", "b.name", formattedTime("t.requested_at"), "t.status", "(SELECT COUNT(*) FROM tr_stock_transfer_receipts r WHERE r.transfer_id=t.id)"},
		"tr_stock_transfers t JOIN ms_stock_locations a ON a.id=t.from_location_id JOIN ms_stock_locations b ON b.id=t.to_location_id", "a,b", "t.id"},
	"adjustments": {"Penyesuaian stok", "stock.adjust",
		[]OperationColumn{textColumn("Referensi"), textColumn("Lokasi"), textColumn("Alasan"), timeColumn("Waktu"), statusColumn("Status")},
		[]string{"CONCAT('Penyesuaian #',a.id)", "x.name", "a.reason", formattedTime("a.adjusted_at"), "a.status"},
		"tr_stock_adjustments a JOIN ms_stock_locations x ON x.id=a.location_id", "x", "a.id"},
}

func (view OperationView) List(ctx context.Context, division int64, outlets []int64, offset int64) ([]OperationRow, error) {
	if len(outlets) == 0 {
		return []OperationRow{}, nil
	}
	var conditions []string
	var args []any
	for _, scope := range strings.Split(view.Scope, ",") {
		conditions = append(conditions, scope+".division_id=? AND "+scope+".outlet_id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(outlets)), ",")+")")
		args = append(args, division)
		for _, outlet := range outlets {
			args = append(args, outlet)
		}
	}
	args = append(args, offset)
	encoded, err := db.Select[string](ctx, "SELECT JSON_ARRAY("+strings.Join(view.Cells, ",")+") FROM "+view.Source+
		" WHERE ("+strings.Join(conditions, ") OR (")+") ORDER BY "+view.Order+" DESC LIMIT 26 OFFSET ?", args...)
	if err != nil {
		return nil, err
	}
	rows := make([]OperationRow, len(encoded))
	for i, cells := range encoded {
		if rows[i].Cells, err = decodeCells(cells); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// decodeCells keeps decimals exact by reading JSON numbers as their literal text.
func decodeCells(encoded string) ([]*string, error) {
	decoder := json.NewDecoder(strings.NewReader(encoded))
	decoder.UseNumber()
	var values []any
	if err := decoder.Decode(&values); err != nil {
		return nil, err
	}
	cells := make([]*string, len(values))
	for i, value := range values {
		if value != nil {
			cell := fmt.Sprint(value)
			cells[i] = &cell
		}
	}
	return cells, nil
}
