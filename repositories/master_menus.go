package repositories

import (
	"context"

	"go.laravel.com/db"
)

// MenuStockItem is an active stock item that a new menu's recipe may consume.
type MenuStockItem struct {
	ID       int64  `json:"id"`
	OutletID int64  `db:"outlet_id" json:"outletId"`
	Name     string `json:"name"`
	Unit     string `json:"unit"`
}

type MenuPrice struct {
	Channel string
	Amount  string
}

// NewStockItem is an ingredient created with the menu; recipes refer to it by a negative Ref.
type NewStockItem struct {
	Ref              int64
	Code, Name, Unit string
}

type NewMenuVariant struct {
	Code, Name  string
	Prices      []MenuPrice
	Ingredients []RecipeIngredient
	Modifiers   []ModifierGroup
}

// NewMenu is a menu item with its variants, prices and recipe, saved together.
// CategoryName, when set, creates a category with CategoryCode instead of using CategoryID.
type NewMenu struct {
	OutletID, DivisionID, CategoryID int64
	CategoryCode, CategoryName       string
	Code, Name, BrandName            string
	Active                           bool
	StockItems                       []NewStockItem
	Variants                         []NewMenuVariant
}

func (MasterDB) MenuStockItems(ctx context.Context, divisionID, outletID int64) ([]MenuStockItem, error) {
	return db.Select[MenuStockItem](ctx, "SELECT id,outlet_id,name,base_unit_code AS unit FROM ms_stock_items WHERE active=1 AND division_id=? AND (?=0 OR outlet_id=?) ORDER BY name,id", divisionID, outletID, outletID)
}

// TakenCodes lists codes in an outlet's items, categories or stock items that start with prefix.
func (MasterDB) TakenCodes(ctx context.Context, table string, outletID int64, prefix string) ([]string, error) {
	if table != "ms_items" && table != "ms_categories" && table != "ms_stock_items" {
		return nil, ErrMasterRowMissing
	}
	return db.Select[string](ctx, "SELECT code FROM "+table+" WHERE outlet_id=? AND code LIKE CONCAT(?, '%')", outletID, prefix)
}

func (MasterDB) CreateMenu(ctx context.Context, menu NewMenu) (int64, error) {
	var itemID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockMenuStockItems(ctx, menu); err != nil {
			return err
		}
		created, err := insertMenuStockItems(ctx, menu)
		if err != nil {
			return err
		}
		var category any
		if menu.CategoryName != "" {
			result, err := db.Exec(ctx, "INSERT INTO ms_categories(outlet_id,division_id,code,name) VALUES(?,?,?,?)",
				menu.OutletID, menu.DivisionID, menu.CategoryCode, menu.CategoryName)
			if err != nil {
				return err
			}
			if category, err = result.LastInsertId(); err != nil {
				return err
			}
		} else if menu.CategoryID > 0 {
			category = menu.CategoryID
		}
		var brand any
		if menu.BrandName != "" {
			brand = menu.BrandName
		}
		result, err := db.Exec(ctx, "INSERT INTO ms_items(outlet_id,division_id,category_id,code,name,brand_name,kind,active) VALUES(?,?,?,?,?,?,'MENU',?)",
			menu.OutletID, menu.DivisionID, category, menu.Code, menu.Name, brand, menu.Active)
		if err != nil {
			return err
		}
		if itemID, err = result.LastInsertId(); err != nil {
			return err
		}
		for _, variant := range menu.Variants {
			if err := insertMenuVariant(ctx, menu, itemID, variant, created); err != nil {
				return err
			}
		}
		return nil
	})
	return itemID, err
}

func lockMenuStockItems(ctx context.Context, menu NewMenu) error {
	for _, variant := range menu.Variants {
		if err := lockModifierStock(ctx, menu.OutletID, variant.Modifiers); err != nil {
			return err
		}
		for _, ingredient := range variant.Ingredients {
			if ingredient.StockItemID < 0 {
				continue
			}
			matches, err := db.Select[int64](ctx, "SELECT id FROM ms_stock_items WHERE id=? AND outlet_id=? AND active=1 FOR UPDATE", ingredient.StockItemID, menu.OutletID)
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

func insertMenuStockItems(ctx context.Context, menu NewMenu) (map[int64]int64, error) {
	created := map[int64]int64{}
	for _, item := range menu.StockItems {
		result, err := db.Exec(ctx, "INSERT INTO ms_stock_items(outlet_id,division_id,code,name,base_unit_code) VALUES(?,?,?,?,?)",
			menu.OutletID, menu.DivisionID, item.Code, item.Name, item.Unit)
		if err != nil {
			return nil, err
		}
		if created[item.Ref], err = result.LastInsertId(); err != nil {
			return nil, err
		}
	}
	return created, nil
}

func insertMenuVariant(ctx context.Context, menu NewMenu, itemID int64, variant NewMenuVariant, created map[int64]int64) error {
	result, err := db.Exec(ctx, "INSERT INTO ms_item_variants(outlet_id,division_id,item_id,code,name,track_stock) VALUES(?,?,?,?,?,?)",
		menu.OutletID, menu.DivisionID, itemID, variant.Code, variant.Name, len(variant.Ingredients) > 0)
	if err != nil {
		return err
	}
	variantID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	for _, price := range variant.Prices {
		if _, err := db.Exec(ctx, "INSERT INTO ms_variant_prices(outlet_id,division_id,variant_id,channel_code,valid_from,amount) VALUES(?,?,?,?,CURRENT_TIMESTAMP(6),?)",
			menu.OutletID, menu.DivisionID, variantID, price.Channel, price.Amount); err != nil {
			return err
		}
	}
	for _, ingredient := range variant.Ingredients {
		stockID := ingredient.StockItemID
		if stockID < 0 {
			stockID = created[stockID]
		}
		if _, err := db.Exec(ctx, "INSERT INTO ms_variant_components(outlet_id,variant_id,stock_item_id,qty_per_sale) VALUES(?,?,?,?)",
			menu.OutletID, variantID, stockID, ingredient.Quantity); err != nil {
			return err
		}
	}
	for _, group := range variant.Modifiers {
		groupID, err := insertModifierGroup(ctx, variantID, group)
		if err != nil {
			return err
		}
		for _, option := range group.Options {
			stockID := option.StockItemID
			if stockID < 0 {
				stockID = created[stockID]
			}
			if err := insertModifierOption(ctx, groupID, option, stockID); err != nil {
				return err
			}
		}
	}
	return nil
}

// TakenVariantCodes lists the variant codes already used by one item.
func (MasterDB) TakenVariantCodes(ctx context.Context, itemID int64) ([]string, error) {
	return db.Select[string](ctx, "SELECT code FROM ms_item_variants WHERE item_id=?", itemID)
}
