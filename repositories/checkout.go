package repositories

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/db"
)

var ErrCheckoutUnavailable = errors.New("checkout price, shift, stock or payment unavailable")

// ErrNoSalesLocation means the register's outlet has no active default sales location.
var ErrNoSalesLocation = errors.New("outlet has no default sales location")

// StockShortError names the stock item that the default sales location cannot cover.
type StockShortError struct{ Location, Item string }

func (e StockShortError) Error() string { return "not enough " + e.Item + " at " + e.Location }

type CheckoutProduct struct {
	ID       int64   `json:"id"`
	OutletID int64   `db:"outlet_id" json:"outletId"`
	Name     string  `json:"name"`
	Channel  string  `json:"channel"`
	Amount   string  `json:"amount"`
	Barcode  *string `json:"barcode"`
	Code     string  `json:"code"`
	Category string  `json:"category,omitempty"`
	// Tiers hold the lower unit prices that apply from a larger quantity.
	Tiers []PriceTier `json:"tiers"`
}

type PriceTier struct {
	MinQuantity string `json:"minQuantity"`
	Amount      string `json:"amount"`
}

func (TransactionsDB) CheckoutProducts(ctx context.Context, division int64, outlets []int64) ([]CheckoutProduct, error) {
	products := []CheckoutProduct{}
	for _, outlet := range outlets {
		type priceRow struct {
			CheckoutProduct
			MinQuantity string `db:"min_quantity"`
		}
		rows, err := db.Select[priceRow](ctx, `SELECT v.id,p.outlet_id,CONCAT(i.name,' / ',v.name) AS name,p.channel_code AS channel,CAST(p.amount AS CHAR) AS amount,CAST(p.min_quantity AS CHAR) AS min_quantity,v.barcode,COALESCE(v.sku,i.code) AS code,COALESCE(cat.name,'') AS category
   FROM ms_variant_prices p JOIN ms_item_variants v ON v.id=p.variant_id AND v.outlet_id=p.outlet_id JOIN ms_items i ON i.id=v.item_id
   LEFT JOIN ms_categories cat ON cat.id=i.category_id
   WHERE p.division_id=? AND p.outlet_id=? AND v.active=1 AND i.active=1
   AND p.channel_code IN ('WALK_IN','DINE_IN','TAKEAWAY','DELIVERY') AND p.valid_from<=CURRENT_TIMESTAMP(6)
   AND (p.valid_until IS NULL OR p.valid_until>CURRENT_TIMESTAMP(6))
   AND NOT EXISTS(SELECT 1 FROM ms_variant_prices newer WHERE newer.variant_id=p.variant_id AND newer.outlet_id=p.outlet_id
    AND newer.division_id=p.division_id AND newer.channel_code=p.channel_code AND newer.min_quantity=p.min_quantity AND newer.valid_from>p.valid_from
    AND newer.valid_from<=CURRENT_TIMESTAMP(6) AND (newer.valid_until IS NULL OR newer.valid_until>CURRENT_TIMESTAMP(6)))
   ORDER BY name,v.id,p.channel_code,p.min_quantity`, division, outlet)
		if err != nil {
			return nil, err
		}
		products = append(products, groupPriceTiers(rows, func(r priceRow) (CheckoutProduct, string, bool) {
			quantity, _ := strconv.ParseFloat(r.MinQuantity, 64)
			return r.CheckoutProduct, r.MinQuantity, quantity <= 1
		})...)
	}
	return products, nil
}

type Checkout struct {
	Division, Outlet, Register, Shift, Location, Variant, User int64
	Code, Channel, Quantity, Method, Tendered, Reference       string
	OptionIDs                                                  []int64
	Lines                                                      []CheckoutLine
}

func (c Checkout) Post(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		registers, err := db.Select[int64](ctx, "SELECT id FROM ms_cash_registers WHERE id=? AND outlet_id=? AND division_id=? AND active=1 FOR UPDATE", c.Register, c.Outlet, c.Division)
		if err != nil {
			return err
		}
		if len(registers) != 1 {
			return ErrCheckoutUnavailable
		}
		shifts, err := db.Select[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE id=? AND cash_register_id=? AND status='OPEN' FOR UPDATE", c.Shift, c.Register)
		if err != nil {
			return err
		}
		if len(shifts) != 1 {
			return ErrCheckoutUnavailable
		}
		locations, err := db.Select[int64](ctx, "SELECT id FROM ms_stock_locations WHERE outlet_id=? AND division_id=? AND is_sales_default=1 AND active=1 AND kind<>'QUARANTINE' FOR UPDATE", c.Outlet, c.Division)
		if err != nil {
			return err
		}
		if len(locations) != 1 {
			return ErrNoSalesLocation
		}
		c.Location = locations[0]
		result, err := db.Exec(ctx, `INSERT INTO tr_sales_orders(outlet_id,division_id,cashier_id,order_code,invoice_number,channel_code,ordered_at,status,created_shift_id)
   VALUES (?,?,?,?,?,?,CURRENT_TIMESTAMP(6),'COMPLETED',?)`, c.Outlet, c.Division, c.User, c.Code, c.Code, c.Channel, c.Shift)
		if err != nil {
			return err
		}
		order, err := result.LastInsertId()
		if err != nil {
			return err
		}
		lines := c.Lines
		if len(lines) == 0 {
			lines = []CheckoutLine{{Variant: c.Variant, Quantity: c.Quantity, OptionIDs: c.OptionIDs}}
		}
		for index, item := range lines {
			if err := c.postLine(ctx, order, index+1, item); err != nil {
				return err
			}
		}
		total, err := db.Select[string](ctx, `SELECT CAST(q.total AS CHAR) FROM
   (SELECT SUM(`+saleLineTotal+`) AS total FROM tr_sales_order_lines l WHERE l.order_id=?) q
   WHERE q.total BETWEEN 0.01 AND 9999999999999999.99
   AND (?<>'CASH' OR CAST(? AS DECIMAL(18,2))>=q.total)`, order, c.Method, c.Tendered)
		if err != nil {
			return err
		}
		if len(total) != 1 {
			return ErrCheckoutUnavailable
		}
		paymentKey := "POS-" + c.Code
		if c.Method == "QRIS" {
			paymentKey = fmt.Sprintf("QRIS-%x", sha256.Sum256([]byte(c.Reference)))
		}
		_, err = db.Exec(ctx, `INSERT INTO tr_payments(order_id,method_code,amount,paid_at,external_reference,idempotency_key,cashier_shift_id,tendered_amount)
   VALUES (?,?,?,CURRENT_TIMESTAMP(6),NULLIF(?,''),?,?,NULLIF(?,''))`, order, c.Method, total[0], c.Reference, paymentKey, c.Shift, c.Tendered)
		if err != nil {
			return err
		}
		return nil
	})
}

type CheckoutLine struct {
	Variant   int64   `json:"variant"`
	Quantity  string  `json:"quantity"`
	OptionIDs []int64 `json:"optionIds"`
}

// groupPriceTiers folds ordered price rows into one product per variant and channel:
// the base row (minimum quantity of at most 1) supplies the price, later rows become tiers.
func groupPriceTiers[T any](rows []T, split func(T) (CheckoutProduct, string, bool)) []CheckoutProduct {
	products := []CheckoutProduct{}
	index := map[string]int{}
	for _, row := range rows {
		product, minimum, base := split(row)
		key := fmt.Sprintf("%d:%d:%s", product.ID, product.OutletID, product.Channel)
		position, seen := index[key]
		if base {
			if seen {
				continue
			}
			product.Tiers = []PriceTier{}
			index[key] = len(products)
			products = append(products, product)
			continue
		}
		if seen {
			products[position].Tiers = append(products[position].Tiers, PriceTier{MinQuantity: minimum, Amount: product.Amount})
		}
	}
	return products
}

func (c Checkout) postLine(ctx context.Context, order int64, lineNumber int, item CheckoutLine) error {
	type price struct {
		Amount     string
		TrackStock bool
	}
	prices, err := db.Select[price](ctx, `SELECT CAST(p.amount AS CHAR) AS amount,v.track_stock FROM ms_item_variants v JOIN ms_items i ON i.id=v.item_id
   JOIN ms_variant_prices p ON p.variant_id=v.id AND p.outlet_id=v.outlet_id
   WHERE v.id=? AND v.outlet_id=? AND p.division_id=? AND v.active=1 AND i.active=1
   AND p.channel_code=? AND p.min_quantity<=CAST(? AS DECIMAL(18,4))
   AND p.valid_from<=CURRENT_TIMESTAMP(6) AND (p.valid_until IS NULL OR p.valid_until>CURRENT_TIMESTAMP(6))
   ORDER BY p.min_quantity DESC, p.valid_from DESC LIMIT 1`, item.Variant, c.Outlet, c.Division, c.Channel, item.Quantity)
	if err != nil {
		return err
	}
	if len(prices) != 1 {
		return ErrCheckoutUnavailable
	}
	if prices[0].TrackStock {
		recipes, err := db.Select[int64](ctx, "SELECT COUNT(*) FROM ms_variant_components WHERE variant_id=?", item.Variant)
		if err != nil {
			return err
		}
		if recipes[0] == 0 {
			return ErrCheckoutUnavailable
		}
	}
	result, err := db.Exec(ctx, `INSERT INTO tr_sales_order_lines(order_id,variant_id,line_no,item_name,variant_name,sku_snapshot,barcode_snapshot,quantity,unit_price)
   SELECT ?,v.id,?,i.name,v.name,v.sku,v.barcode,?,? FROM ms_item_variants v JOIN ms_items i ON i.id=v.item_id WHERE v.id=?`,
		order, lineNumber, item.Quantity, prices[0].Amount, item.Variant)
	if err != nil {
		return err
	}
	line, err := result.LastInsertId()
	if err != nil {
		return err
	}
	options, err := checkoutOptions(ctx, item.Variant, item.OptionIDs)
	if err != nil {
		return err
	}
	for _, option := range options {
		_, err = db.Exec(ctx, `INSERT INTO tr_sales_line_modifiers(sales_line_id,option_id,name_snapshot,quantity,price_snapshot)
    VALUES (?,?,?,?,?)`, line, *option.ID, option.Name, item.Quantity, option.Amount)
		if err != nil {
			return err
		}
	}
	return c.consumeStock(ctx, line, item, prices[0].TrackStock)
}

// lineStockNeeds sums, per stock item, what one sales line consumes: its recipe (when the
// variant tracks stock) plus every chosen modifier option linked to a stock item.
const lineStockNeeds = `SELECT x.stock_item_id, ROUND(SUM(x.qty)*CAST(? AS DECIMAL(18,4)),6) AS needed FROM (
   SELECT c.stock_item_id, c.qty_per_sale AS qty FROM ms_variant_components c WHERE ?=1 AND c.variant_id=?
   UNION ALL
   SELECT o.stock_item_id, o.qty_per_sale FROM tr_sales_line_modifiers m JOIN ms_modifier_options o ON o.id=m.option_id
   WHERE m.sales_line_id=? AND o.stock_item_id IS NOT NULL
  ) x GROUP BY x.stock_item_id`

func (c Checkout) consumeStock(ctx context.Context, line int64, item CheckoutLine, trackStock bool) error {
	args := []any{item.Quantity, trackStock, item.Variant, line}
	type need struct {
		Item     string
		Location string
		Invalid  bool
	}
	needs, err := db.Select[need](ctx, `SELECT i.name AS item, x.name AS location, r.needed<=0 OR r.needed>999999999999.999999 AS invalid
   FROM (`+lineStockNeeds+`) r JOIN ms_stock_items i ON i.id=r.stock_item_id JOIN ms_stock_locations x ON x.id=?
   WHERE r.needed<=0 OR r.needed>999999999999.999999
   OR COALESCE((SELECT SUM(m.quantity_delta) FROM tr_stock_movements m WHERE m.stock_item_id=r.stock_item_id AND m.location_id=x.id),0)<r.needed
   ORDER BY invalid DESC, i.name LIMIT 1`,
		append(args, c.Location)...)
	if err != nil {
		return err
	}
	if len(needs) != 0 {
		if needs[0].Invalid {
			return ErrCheckoutUnavailable
		}
		return StockShortError{Location: needs[0].Location, Item: needs[0].Item}
	}
	_, err = db.Exec(ctx, `INSERT INTO tr_stock_movements(outlet_id,location_id,stock_item_id,occurred_at,source_type,source_line_id,quantity_delta)
   SELECT ?,?,r.stock_item_id,CURRENT_TIMESTAMP(6),'SALE',?,-r.needed FROM (`+lineStockNeeds+`) r`,
		append([]any{c.Outlet, c.Location, line}, args...)...)
	return err
}

type CheckoutOption struct {
	ID        *int64 `json:"id"`
	VariantID int64  `db:"variant_id" json:"variantId"`
	GroupID   int64  `db:"group_id" json:"groupId"`
	GroupName string `db:"group_name" json:"groupName"`
	Min       int    `json:"min"`
	Max       int    `json:"max"`
	Name      string `json:"name"`
	Amount    string `json:"amount"`
}

func (TransactionsDB) CheckoutOptions(ctx context.Context, variant int64) ([]CheckoutOption, error) {
	return db.Select[CheckoutOption](ctx, `SELECT o.id,g.variant_id,g.id AS group_id,g.name AS group_name,g.min_choices AS min,g.max_choices AS max,
  COALESCE(o.name,'') AS name,COALESCE(CAST(o.price_delta AS CHAR),'0') AS amount
  FROM ms_modifier_groups g LEFT JOIN ms_modifier_options o ON o.group_id=g.id WHERE g.variant_id=? ORDER BY g.id,o.id`, variant)
}

func checkoutOptions(ctx context.Context, variant int64, ids []int64) ([]CheckoutOption, error) {
	choices, err := (TransactionsDB{}).CheckoutOptions(ctx, variant)
	if err != nil {
		return nil, err
	}
	picked := []CheckoutOption{}
	counts := map[int64]int{}
	for _, choice := range choices {
		if choice.ID != nil && slices.Contains(ids, *choice.ID) {
			picked = append(picked, choice)
			counts[choice.GroupID]++
		}
	}
	if len(picked) != len(ids) {
		return nil, ErrCheckoutUnavailable
	}
	for _, choice := range choices {
		if counts[choice.GroupID] < choice.Min || counts[choice.GroupID] > choice.Max {
			return nil, ErrCheckoutUnavailable
		}
	}
	return picked, nil
}
