package repositories

import (
	"context"

	"go.laravel.com/db"
)

type RecipeIngredient struct {
	StockItemID int64  `db:"stock_item_id" json:"stockItemId"`
	Quantity    string `db:"quantity" json:"quantity"`
}

type RecipeComponent struct {
	VariantID   int64  `db:"variant_id" json:"variantId"`
	StockItemID int64  `db:"stock_item_id" json:"stockItemId"`
	Quantity    string `db:"quantity" json:"quantity"`
}

type RecipeStockItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Unit string `json:"unit"`
}

type RecipeData struct {
	Components []RecipeComponent `json:"components"`
	StockItems []RecipeStockItem `json:"stockItems"`
}

func (MasterDB) Recipe(ctx context.Context, itemID int64) (RecipeData, error) {
	components, err := db.Select[RecipeComponent](ctx, `SELECT c.variant_id,c.stock_item_id,CAST(c.qty_per_sale AS CHAR) AS quantity
		FROM ms_variant_components c JOIN ms_item_variants v ON v.id=c.variant_id
		WHERE v.item_id=? ORDER BY c.stock_item_id`, itemID)
	if err != nil {
		return RecipeData{}, err
	}
	stockItems, err := db.Select[RecipeStockItem](ctx, "SELECT id,name,base_unit_code AS unit FROM ms_stock_items WHERE active=1 AND outlet_id=(SELECT outlet_id FROM ms_items WHERE id=?) ORDER BY name,id", itemID)
	return RecipeData{Components: components, StockItems: stockItems}, err
}

func (store MasterDB) SaveRecipe(ctx context.Context, itemID, divisionID, variantID int64, ingredients []RecipeIngredient) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		items, err := db.Select[int64](ctx, "SELECT outlet_id FROM ms_items WHERE id=? AND division_id=? AND kind IN ('MENU','RETAIL') FOR UPDATE", itemID, divisionID)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return ErrMasterRowMissing
		}
		outlet := items[0]
		if variantID == 0 {
			variants, err := db.Select[int64](ctx, "SELECT id FROM ms_item_variants WHERE item_id=?", itemID)
			if err != nil {
				return err
			}
			if len(variants) != 0 || len(ingredients) == 0 {
				return ErrMasterRowMissing
			}
			result, err := db.Exec(ctx, "INSERT INTO ms_item_variants(outlet_id,division_id,item_id,code,name) VALUES(?,?,?,'DEFAULT','Default')", outlet, divisionID, itemID)
			if err != nil {
				return err
			}
			variantID, err = result.LastInsertId()
			if err != nil {
				return err
			}
		} else {
			variants, err := db.Select[int64](ctx, "SELECT id FROM ms_item_variants WHERE id=? AND item_id=?", variantID, itemID)
			if err != nil {
				return err
			}
			if len(variants) == 0 {
				return ErrMasterRowMissing
			}
		}
		for _, ingredient := range ingredients {
			matches, err := db.Select[int64](ctx, "SELECT id FROM ms_stock_items WHERE id=? AND outlet_id=? AND active=1 FOR UPDATE", ingredient.StockItemID, outlet)
			if err != nil {
				return err
			}
			if len(matches) == 0 {
				return ErrRecipeStockItem
			}
		}
		if _, err := db.Exec(ctx, "DELETE FROM ms_variant_components WHERE variant_id=?", variantID); err != nil {
			return err
		}
		for _, ingredient := range ingredients {
			if _, err := db.Exec(ctx, "INSERT INTO ms_variant_components(outlet_id,variant_id,stock_item_id,qty_per_sale) VALUES(?,?,?,?)",
				outlet, variantID, ingredient.StockItemID, ingredient.Quantity); err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, "UPDATE ms_item_variants SET track_stock=? WHERE id=?", len(ingredients) > 0, variantID)
		return err
	})
}
