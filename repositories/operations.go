package repositories

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

type Operation struct {
	Reference string `json:"reference"`
	Subject   string `json:"subject"`
	Detail    string `json:"detail"`
	Status    string `json:"status"`
}

type OperationView struct {
	Title      string
	Permission string
	Fields     string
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

var OperationViews = map[string]OperationView{
	"payments": {"Pembayaran", "payment.capture",
		"COALESCE(s.invoice_number,s.order_code), o.name, CONCAT('Rp ',p.amount,' | ',DATE_FORMAT(p.paid_at,'%d/%m/%Y %H:%i')), p.method_code",
		"tr_payments p JOIN tr_sales_orders s ON s.id=p.order_id JOIN ms_outlets o ON o.id=s.outlet_id", "s", "p.id"},
	"transfer-receipts": {"Penerimaan transfer", "transfer.manage",
		"r.receipt_no, t.transfer_no, CONCAT(x.name,' | ',DATE_FORMAT(r.received_at,'%d/%m/%Y %H:%i')), 'RECEIVED'",
		"tr_stock_transfer_receipts r JOIN tr_stock_transfers t ON t.id=r.transfer_id JOIN ms_stock_locations x ON x.id=t.to_location_id", "x", "r.id"},
	"shifts": {"Shift kasir", "shift.manage",
		"r.name, o.name, CONCAT(DATE_FORMAT(s.opened_at,'%d/%m/%Y %H:%i'),' | Modal awal: Rp ',s.opening_cash, ' | Kas seharusnya: Rp '," + expectedCash + ", IF(s.counted_cash IS NULL,'',CONCAT(' | Kas fisik: Rp ',s.counted_cash,' | Selisih: Rp ',s.counted_cash-" + expectedCash + "))), s.status",
		"tr_cashier_shifts s JOIN ms_cash_registers r ON r.id=s.cash_register_id JOIN ms_outlets o ON o.id=r.outlet_id", "r", "s.id"},
	"cash": {"Arus kas", "shift.manage",
		"r.name, m.reason, CONCAT('Rp ',m.amount,' | ',DATE_FORMAT(m.moved_at,'%d/%m/%Y %H:%i')), m.movement_type",
		"tr_cashier_cash_movements m JOIN tr_cashier_shifts s ON s.id=m.cashier_shift_id JOIN ms_cash_registers r ON r.id=s.cash_register_id", "r", "m.id"},
	"refunds": {"Retur pelanggan", "refund.create",
		"s.order_code, COALESCE(f.reason,f.return_reason_code,''), CONCAT('Rp ',COALESCE((SELECT SUM(l.amount) FROM tr_refund_lines l WHERE l.refund_id=f.id),0)), f.status",
		"tr_refunds f JOIN tr_sales_orders s ON s.id=f.order_id", "s", "f.id"},
	"supplier-returns": {"Retur pemasok", "purchase.manage",
		"p.po_number, COALESCE(f.reason,f.return_reason_code,''), CONCAT('Rp ',COALESCE((SELECT SUM(l.amount) FROM tr_refund_lines l WHERE l.refund_id=f.id),0)), f.status",
		"tr_refunds f JOIN tr_purchase_orders p ON p.id=f.purchase_order_id", "p", "f.id"},
	"purchases": {"Pesanan pembelian", "purchase.manage",
		"p.po_number, s.name, CONCAT((SELECT COUNT(*) FROM tr_purchase_order_lines l WHERE l.po_id=p.id),' baris barang | ',DATE_FORMAT(p.ordered_at,'%d/%m/%Y %H:%i')), p.status",
		"tr_purchase_orders p JOIN ms_suppliers s ON s.id=p.supplier_id", "p", "p.id"},
	"receipts": {"Penerimaan barang", "receipt.manage",
		"g.receipt_no, p.po_number, CONCAT(x.name,' | ',DATE_FORMAT(g.received_at,'%d/%m/%Y %H:%i')), 'RECEIVED'",
		"tr_goods_receipts g JOIN tr_purchase_orders p ON p.id=g.po_id JOIN ms_stock_locations x ON x.id=g.location_id", "p", "g.id"},
	"transfers": {"Transfer stok", "transfer.manage",
		"t.transfer_no, CONCAT(a.name,' > ',b.name), CONCAT((SELECT COUNT(*) FROM tr_stock_transfer_receipts r WHERE r.transfer_id=t.id),' penerimaan | ',DATE_FORMAT(t.requested_at,'%d/%m/%Y %H:%i')), t.status",
		"tr_stock_transfers t JOIN ms_stock_locations a ON a.id=t.from_location_id JOIN ms_stock_locations b ON b.id=t.to_location_id", "a,b", "t.id"},
	"adjustments": {"Penyesuaian stok", "stock.adjust",
		"CONCAT('Penyesuaian #',a.id), x.name, CONCAT(a.reason,' | ',DATE_FORMAT(a.adjusted_at,'%d/%m/%Y %H:%i')), a.status",
		"tr_stock_adjustments a JOIN ms_stock_locations x ON x.id=a.location_id", "x", "a.id"},
}

func (view OperationView) List(ctx context.Context, division int64, outlets []int64, offset int64) ([]Operation, error) {
	if len(outlets) == 0 {
		return []Operation{}, nil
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
	return db.Select[Operation](ctx, "SELECT q.reference,q.subject,q.detail,q.status FROM (SELECT "+view.Fields+
		" FROM "+view.Source+" WHERE ("+strings.Join(conditions, ") OR (")+") ORDER BY "+view.Order+
		" DESC LIMIT 26 OFFSET ?) AS q(reference,subject,detail,status)", args...)
}
