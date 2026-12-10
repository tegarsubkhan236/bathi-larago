package repositories

import (
	"context"
	"slices"

	"go.laravel.com/db"
)

// ModifierOption is one choice in a modifier group. StockItemID 0 means it uses no stock;
// a negative id refers to a stock item created together with a new menu.
type ModifierOption struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Price       string `json:"price"`
	StockItemID int64  `json:"stockItemId"`
	Quantity    string `json:"quantity"`
	StockName   string `json:"stockName,omitempty"`
	StockUnit   string `json:"stockUnit,omitempty"`
}

// ModifierGroup is a set of extra choices shown at checkout for one product variant.
type ModifierGroup struct {
	ID        int64            `json:"id"`
	VariantID int64            `json:"variantId"`
	Name      string           `json:"name"`
	Min       int              `json:"min"`
	Max       int              `json:"max"`
	Options   []ModifierOption `json:"options"`
}

type modifierRow struct {
	GroupID     int64  `db:"group_id"`
	VariantID   int64  `db:"variant_id"`
	GroupName   string `db:"group_name"`
	Min         int    `db:"min_choices"`
	Max         int    `db:"max_choices"`
	OptionID    *int64 `db:"option_id"`
	Name        string `db:"name"`
	Price       string `db:"price"`
	StockItemID int64  `db:"stock_item_id"`
	Quantity    string `db:"quantity"`
	StockName   string `db:"stock_name"`
	StockUnit   string `db:"stock_unit"`
}

// Modifiers lists the modifier groups and options of every variant of an item.
func (MasterDB) Modifiers(ctx context.Context, itemID int64) ([]ModifierGroup, error) {
	rows, err := db.Select[modifierRow](ctx, `SELECT g.id AS group_id,g.variant_id,g.name AS group_name,g.min_choices,g.max_choices,
  o.id AS option_id,COALESCE(o.name,'') AS name,COALESCE(CAST(o.price_delta AS CHAR),'0') AS price,
  COALESCE(o.stock_item_id,0) AS stock_item_id,COALESCE(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(o.qty_per_sale AS CHAR))),'') AS quantity,
  COALESCE(s.name,'') AS stock_name,COALESCE(s.base_unit_code,'') AS stock_unit
  FROM ms_modifier_groups g JOIN ms_item_variants v ON v.id=g.variant_id
  LEFT JOIN ms_modifier_options o ON o.group_id=g.id LEFT JOIN ms_stock_items s ON s.id=o.stock_item_id
  WHERE v.item_id=? ORDER BY g.variant_id,g.id,o.id`, itemID)
	if err != nil {
		return nil, err
	}
	groups := []ModifierGroup{}
	for _, row := range rows {
		if len(groups) == 0 || groups[len(groups)-1].ID != row.GroupID {
			groups = append(groups, ModifierGroup{ID: row.GroupID, VariantID: row.VariantID, Name: row.GroupName,
				Min: row.Min, Max: row.Max, Options: []ModifierOption{}})
		}
		if row.OptionID != nil {
			group := &groups[len(groups)-1]
			group.Options = append(group.Options, ModifierOption{ID: *row.OptionID, Name: row.Name, Price: row.Price,
				StockItemID: row.StockItemID, Quantity: row.Quantity, StockName: row.StockName, StockUnit: row.StockUnit})
		}
	}
	return groups, nil
}

// SaveModifiers replaces a variant's modifier groups with groups: rows with an id are
// updated, rows without one are added, and rows that are left out are removed.
func (MasterDB) SaveModifiers(ctx context.Context, itemID, divisionID, variantID int64, groups []ModifierGroup) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		outlets, err := db.Select[int64](ctx, `SELECT i.outlet_id FROM ms_items i JOIN ms_item_variants v ON v.item_id=i.id
   WHERE i.id=? AND i.division_id=? AND i.kind='MENU' AND v.id=? FOR UPDATE`, itemID, divisionID, variantID)
		if err != nil {
			return err
		}
		if len(outlets) == 0 {
			return ErrMasterRowMissing
		}
		if err := lockModifierStock(ctx, outlets[0], groups); err != nil {
			return err
		}
		type current struct {
			GroupID  int64  `db:"group_id"`
			OptionID *int64 `db:"option_id"`
		}
		existing, err := db.Select[current](ctx, `SELECT g.id AS group_id,o.id AS option_id FROM ms_modifier_groups g
   LEFT JOIN ms_modifier_options o ON o.group_id=g.id WHERE g.variant_id=? FOR UPDATE`, variantID)
		if err != nil {
			return err
		}
		keptGroups, keptOptions := []int64{}, []int64{}
		for _, group := range groups {
			keptGroups = append(keptGroups, group.ID)
			for _, option := range group.Options {
				keptOptions = append(keptOptions, option.ID)
			}
		}
		knownGroups, knownOptions := map[int64]int64{}, map[int64]int64{}
		for _, row := range existing {
			knownGroups[row.GroupID] = row.GroupID
			if row.OptionID == nil {
				continue
			}
			knownOptions[*row.OptionID] = row.GroupID
			if !slices.Contains(keptOptions, *row.OptionID) {
				if err := removeModifierOption(ctx, *row.OptionID); err != nil {
					return err
				}
			}
		}
		for id := range knownGroups {
			if slices.Contains(keptGroups, id) {
				continue
			}
			if _, err := db.Exec(ctx, "DELETE FROM ms_modifier_groups WHERE id=?", id); err != nil {
				return err
			}
		}
		for _, group := range groups {
			groupID := group.ID
			if groupID != 0 {
				if _, ok := knownGroups[groupID]; !ok {
					return ErrMasterRowMissing
				}
				if _, err := db.Exec(ctx, "UPDATE ms_modifier_groups SET name=?,min_choices=?,max_choices=? WHERE id=?",
					group.Name, group.Min, group.Max, groupID); err != nil {
					return err
				}
			} else if groupID, err = insertModifierGroup(ctx, variantID, group); err != nil {
				return err
			}
			for _, option := range group.Options {
				if option.ID == 0 {
					if err := insertModifierOption(ctx, groupID, option, option.StockItemID); err != nil {
						return err
					}
					continue
				}
				if knownOptions[option.ID] != groupID {
					return ErrMasterRowMissing
				}
				if _, err := db.Exec(ctx, "UPDATE ms_modifier_options SET name=?,price_delta=?,stock_item_id=?,qty_per_sale=? WHERE id=?",
					option.Name, option.Price, nullableStock(option.StockItemID), nullableQuantity(option), option.ID); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// removeModifierOption deletes an option; past sales keep their name and price snapshots.
func removeModifierOption(ctx context.Context, id int64) error {
	if _, err := db.Exec(ctx, "UPDATE tr_sales_line_modifiers SET option_id=NULL WHERE option_id=?", id); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "DELETE FROM ms_modifier_options WHERE id=?", id)
	return err
}

func lockModifierStock(ctx context.Context, outletID int64, groups []ModifierGroup) error {
	for _, group := range groups {
		for _, option := range group.Options {
			if option.StockItemID <= 0 {
				continue
			}
			matches, err := db.Select[int64](ctx, "SELECT id FROM ms_stock_items WHERE id=? AND outlet_id=? AND active=1 FOR UPDATE", option.StockItemID, outletID)
			if err != nil {
				return err
			}
			if len(matches) == 0 {
				return ErrRecipeStockItem
			}
		}
	}
	return nil
}

func insertModifierGroup(ctx context.Context, variantID int64, group ModifierGroup) (int64, error) {
	result, err := db.Exec(ctx, "INSERT INTO ms_modifier_groups(variant_id,name,min_choices,max_choices) VALUES(?,?,?,?)",
		variantID, group.Name, group.Min, group.Max)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func insertModifierOption(ctx context.Context, groupID int64, option ModifierOption, stockItemID int64) error {
	option.StockItemID = stockItemID
	_, err := db.Exec(ctx, "INSERT INTO ms_modifier_options(group_id,name,price_delta,stock_item_id,qty_per_sale) VALUES(?,?,?,?,?)",
		groupID, option.Name, option.Price, nullableStock(stockItemID), nullableQuantity(option))
	return err
}

func nullableStock(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

func nullableQuantity(option ModifierOption) any {
	if option.StockItemID == 0 {
		return nil
	}
	return option.Quantity
}
