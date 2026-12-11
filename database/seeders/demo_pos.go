package seeders

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

const demoFirstOrder = "FNB-DGO-STRUK-001"

type posSeed struct {
	ctx   context.Context
	err   error
	prior string
}

type seededProduct struct {
	variant  int64
	stock    int64
	cost     int64
	modifier int64
}

type seededBranch struct {
	code                                string
	division, outlet                    int64
	cashier, register, floor, warehouse int64
	suppliers                           [2]int64
	products                            [10]seededProduct
}

type seededDivision struct {
	id         int64
	definition demoDivision
	branches   [3]seededBranch
}

func demoPOS(ctx context.Context) error {
	env := config.From(ctx).App.Env
	if env != config.Local && env != config.Testing {
		return fmt.Errorf("demo POS data may only be seeded in local or testing environments")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		firstDivision, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_divisions WHERE code='FNB' FOR UPDATE")
		if err != nil {
			return err
		}
		exists, err := db.Table("tr_sales_orders").WhereEq("division_id", firstDivision).WhereEq("order_code", demoFirstOrder).Exists(ctx)
		if err != nil || exists {
			return err
		}

		seed := &posSeed{ctx: ctx, prior: date.Now(ctx).AddDate(0, 0, -1).Format("2006-01-02") + " 07:00:00"}
		divisions := make([]seededDivision, 0, len(demoDivisions))
		for index, definition := range demoDivisions {
			divisions = append(divisions, seed.catalog(definition, index+1))
			if seed.err != nil {
				return seed.err
			}
		}
		for _, division := range divisions {
			if err := seed.transactions(division); err != nil {
				return fmt.Errorf("seed %s transactions: %w", division.definition.name, err)
			}
		}
		return nil
	})
}

func (s *posSeed) catalog(definition demoDivision, catalogNumber int) seededDivision {
	division := seededDivision{definition: definition, id: s.lookup("SELECT id FROM ms_divisions WHERE code=?", definition.code)}
	for index, branch := range definition.branches {
		outlet := s.lookup("SELECT id FROM ms_outlets WHERE business_id=? AND name=?", division.id, branch.name)
		seeded := seededBranch{
			code: definition.prefix + "-" + branch.code, division: division.id, outlet: outlet,
			cashier:   s.lookup("SELECT id FROM cr_users WHERE email=?", branch.email),
			register:  s.id("ms_cash_registers", db.Values{"division_id": division.id, "outlet_id": outlet, "code": "KAS-01", "name": "Kasir Utama"}),
			floor:     s.id("ms_stock_locations", db.Values{"outlet_id": outlet, "division_id": division.id, "code": "SALES", "name": "Area Penjualan", "kind": "RETAIL", "is_sales_default": true}),
			warehouse: s.location(division.id, outlet, "STORE", "Gudang Outlet", "STORAGE"),
		}
		s.branchCatalog(&seeded, definition, catalogNumber)
		division.branches[index] = seeded
	}
	return division
}

// Every outlet owns its catalog. Items keep the same codes across the outlets of a division so stock can move between them.
func (s *posSeed) branchCatalog(branch *seededBranch, definition demoDivision, catalogNumber int) {
	for index, supplier := range definition.suppliers {
		branch.suppliers[index] = s.id("ms_suppliers", db.Values{
			"outlet_id": branch.outlet, "division_id": branch.division,
			"code": fmt.Sprintf("BT-%s-S%02d", definition.prefix, index+1), "name": supplier.name, "city": supplier.city,
		})
	}
	categories := make(map[string]int64)
	ingredients := make(map[string]int64)
	for index, product := range definition.products {
		category, exists := categories[product.category]
		if !exists {
			category = s.id("ms_categories", db.Values{
				"outlet_id": branch.outlet, "division_id": branch.division,
				"code": fmt.Sprintf("BT-%s-K%02d", definition.prefix, len(categories)+1), "name": product.category,
			})
			categories[product.category] = category
		}
		branch.products[index] = s.product(*branch, definition, catalogNumber, index, product, category, ingredients)
	}
}

func (s *posSeed) product(branch seededBranch, definition demoDivision, catalogNumber, index int, product demoProduct, category int64, ingredients map[string]int64) seededProduct {
	code := "BT-" + definition.prefix + "-" + product.code
	kind := "RETAIL"
	if len(product.recipe) > 0 {
		kind = "MENU"
	}
	owner := db.Values{"outlet_id": branch.outlet, "division_id": branch.division}
	item := s.id("ms_items", merge(owner, db.Values{"category_id": category, "code": code, "name": product.name, "kind": kind}))
	variantFields := merge(owner, db.Values{"item_id": item, "code": "REG", "name": product.variant, "sku": code, "track_stock": true})
	if kind == "RETAIL" {
		variantFields["barcode"] = fmt.Sprintf("200%02d%08d", catalogNumber, index+1)
	}
	variant := s.id("ms_item_variants", variantFields)
	result := seededProduct{variant: variant}
	if kind == "RETAIL" {
		result.stock = s.stock(branch, code, product.name, "PCS", product.cost)
		result.cost = product.cost
		s.component(branch, variant, result.stock, "1")
	} else {
		for _, ingredient := range product.recipe {
			stock, exists := ingredients[ingredient.name]
			if !exists {
				ingredientCode := fmt.Sprintf("BT-%s-B%02d", definition.prefix, len(ingredients)+1)
				stock = s.stock(branch, ingredientCode, ingredient.name, ingredient.unit, ingredient.cost)
				ingredients[ingredient.name] = stock
			}
			s.component(branch, variant, stock, ingredient.quantity)
		}
		first := product.recipe[0]
		result.stock, result.cost = ingredients[first.name], first.cost
		result.modifier = s.modifiers(variant, product.category)
	}
	s.price(branch.division, branch.outlet, variant, channelFor(definition), product.price)
	if definition.code == "FNB" {
		s.price(branch.division, branch.outlet, variant, "TAKEAWAY", product.price)
	}
	if definition.code != "FNB" {
		s.tierPrice(branch.division, branch.outlet, variant, channelFor(definition), "3", product.price*9/10)
	}
	return result
}

func merge(base, extra db.Values) db.Values {
	merged := db.Values{}
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range extra {
		merged[key] = value
	}
	return merged
}

func (s *posSeed) component(branch seededBranch, variant, stock int64, quantity string) {
	s.add("ms_variant_components", db.Values{"outlet_id": branch.outlet, "variant_id": variant, "stock_item_id": stock, "qty_per_sale": quantity})
}

func (s *posSeed) modifiers(variant int64, category string) int64 {
	var group, option, price string
	switch category {
	case "Kopi":
		group, option, price = "Tambahan espresso", "Ekstra satu shot", "6000"
	case "Nonkopi":
		group, option, price = "Tingkat kemanisan", "Kurang manis", "0"
	case "Makanan utama":
		group, option, price = "Lauk tambahan", "Telur mata sapi", "7000"
	default:
		return 0
	}
	id := s.id("ms_modifier_groups", db.Values{"variant_id": variant, "name": group, "min_choices": 0, "max_choices": 1})
	return s.id("ms_modifier_options", db.Values{"group_id": id, "name": option, "price_delta": price})
}

func (s *posSeed) stock(branch seededBranch, code, name, unit string, cost int64) int64 {
	stock := s.id("ms_stock_items", db.Values{"outlet_id": branch.outlet, "division_id": branch.division, "code": code, "name": name, "base_unit_code": unit})
	for _, location := range []int64{branch.floor, branch.warehouse} {
		s.add("tr_stock_movements", db.Values{
			"outlet_id": branch.outlet, "location_id": location, "stock_item_id": stock, "occurred_at": s.prior,
			"source_type": "OPENING", "source_line_id": stock, "quantity_delta": "20", "unit_cost": strconv.FormatInt(cost, 10),
		})
	}
	return stock
}

func (s *posSeed) location(division, outlet int64, code, name, kind string) int64 {
	return s.id("ms_stock_locations", db.Values{"outlet_id": outlet, "division_id": division, "code": code, "name": name, "kind": kind})
}

func (s *posSeed) price(division, outlet, variant int64, channel string, amount int64) {
	s.add("ms_variant_prices", db.Values{
		"division_id": division, "outlet_id": outlet, "variant_id": variant,
		"channel_code": channel, "valid_from": s.prior, "amount": strconv.FormatInt(amount, 10),
	})
}

func (s *posSeed) tierPrice(division, outlet, variant int64, channel string, minimum string, amount int64) {
	s.add("ms_variant_prices", db.Values{
		"division_id": division, "outlet_id": outlet, "variant_id": variant,
		"channel_code": channel, "min_quantity": minimum, "valid_from": s.prior, "amount": strconv.FormatInt(amount, 10),
	})
}

func channelFor(definition demoDivision) string {
	if definition.code == "FNB" {
		return "DINE_IN"
	}
	return "WALK_IN"
}

func (d seededDivision) channel() string { return channelFor(d.definition) }

func (s *posSeed) id(table string, values db.Values) int64 {
	if s.err != nil {
		return 0
	}
	id, err := db.Table(table).InsertGetID(s.ctx, values)
	if err != nil {
		s.err = fmt.Errorf("insert %s: %w", table, err)
	}
	return id
}

func (s *posSeed) add(table string, values db.Values) {
	if s.err == nil {
		if err := db.Table(table).Insert(s.ctx, values); err != nil {
			s.err = fmt.Errorf("insert %s: %w", table, err)
		}
	}
}

func (s *posSeed) lookup(query string, args ...any) int64 {
	if s.err != nil {
		return 0
	}
	id, err := db.SelectOne[int64](s.ctx, query, args...)
	if err != nil {
		s.err = err
	}
	return id
}
