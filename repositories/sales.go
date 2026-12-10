package repositories

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

type Sale struct {
	ID      int64   `json:"id"`
	Code    string  `db:"order_code" json:"code"`
	Invoice *string `db:"invoice_number" json:"invoice"`
	Outlet  string  `json:"outlet"`
	Channel string  `db:"channel_code" json:"channel"`
	Ordered string  `json:"ordered"`
	Status  string  `json:"status"`
	Total   string  `json:"total"`
}

type SaleLine struct {
	Name      string  `json:"name"`
	Variant   *string `json:"variant"`
	Quantity  string  `json:"quantity"`
	UnitPrice string  `db:"unit_price" json:"unitPrice"`
	Extras    *string `json:"extras"`
	Total     string  `json:"total"`
}

type SalePayment struct {
	Method string `db:"method_code" json:"method"`
	Amount string `json:"amount"`
}

type SalesDB struct{}

const saleLineTotal = `ROUND(l.quantity*l.unit_price + COALESCE((SELECT SUM(m.quantity*m.price_snapshot)
 FROM tr_sales_line_modifiers m WHERE m.sales_line_id=l.id),0) - l.discount_amount + l.gratuity_amount + l.tax_amount,2)`

const saleColumns = `SELECT s.id,s.order_code,s.invoice_number,o.name AS outlet,s.channel_code,
 DATE_FORMAT(s.ordered_at,'%d/%m/%Y %H:%i') AS ordered,s.status,
 CAST(COALESCE((SELECT SUM(` + saleLineTotal + `) FROM tr_sales_order_lines l WHERE l.order_id=s.id),0) AS CHAR) AS total
 FROM tr_sales_orders s JOIN ms_outlets o ON o.id=s.outlet_id`

func saleScope(division int64, outlets []int64) (string, []any) {
	placeholders := make([]string, len(outlets))
	args := []any{division}
	for i, id := range outlets {
		placeholders[i] = "?"
		args = append(args, id)
	}
	return " WHERE s.division_id=? AND s.outlet_id IN (" + strings.Join(placeholders, ",") + ")", args
}

func (SalesDB) List(ctx context.Context, division int64, outlets []int64, limit, offset int64) ([]Sale, error) {
	if len(outlets) == 0 {
		return []Sale{}, nil
	}
	where, args := saleScope(division, outlets)
	return db.Select[Sale](ctx, saleColumns+where+" ORDER BY s.ordered_at DESC,s.id DESC LIMIT ? OFFSET ?", append(args, limit, offset)...)
}

func (SalesDB) Find(ctx context.Context, division int64, outlets []int64, id int64) (*Sale, error) {
	if len(outlets) == 0 {
		return nil, nil
	}
	where, args := saleScope(division, outlets)
	sales, err := db.Select[Sale](ctx, saleColumns+where+" AND s.id=?", append(args, id)...)
	if err != nil || len(sales) == 0 {
		return nil, err
	}
	return &sales[0], nil
}

func (SalesDB) Lines(ctx context.Context, id int64) ([]SaleLine, error) {
	return db.Select[SaleLine](ctx, `SELECT l.item_name AS name,l.variant_name AS variant,
 CAST(l.quantity AS CHAR) AS quantity,CAST(l.unit_price AS CHAR) AS unit_price,
 (SELECT GROUP_CONCAT(m.name_snapshot ORDER BY m.id SEPARATOR ', ') FROM tr_sales_line_modifiers m WHERE m.sales_line_id=l.id) AS extras,
 CAST(`+saleLineTotal+` AS CHAR) AS total FROM tr_sales_order_lines l WHERE l.order_id=? ORDER BY l.line_no`, id)
}

func (SalesDB) Payments(ctx context.Context, id int64) ([]SalePayment, error) {
	return db.Select[SalePayment](ctx, `SELECT method_code,CAST(amount AS CHAR) AS amount FROM tr_payments WHERE order_id=? ORDER BY paid_at,id`, id)
}
