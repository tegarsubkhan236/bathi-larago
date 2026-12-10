package services

import (
	"cmp"
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"app/models"
	"app/repositories"
)

type RecipeInput struct {
	BusinessID  int64                           `json:"business_id"`
	OutletID    int64                           `json:"outlet_id"`
	VariantID   int64                           `json:"variant_id"`
	Ingredients []repositories.RecipeIngredient `json:"ingredients"`
}

// Menu items consume ingredients; a retail product consumes exactly one unit of one stock item.
func recipeKind(divisionKind string, itemKind any) bool {
	return (divisionKind == models.FoodBeverage && itemKind == "MENU") || (divisionKind == models.Retail && itemKind == "RETAIL")
}

func isOne(quantity string) bool {
	value, err := strconv.ParseFloat(quantity, 64)
	return err == nil && value == 1
}

var recipeQuantity = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,6})?$`)

func (s *masterService) UpdateRecipe(ctx context.Context, user *models.User, itemID int64, input RecipeInput) error {
	kind, err := s.resolveKind(ctx, input.BusinessID, "")
	if err != nil || input.BusinessID <= 0 || itemID <= 0 {
		return ErrNotFound
	}
	parents, err := s.store.Parent(ctx, "ms_items", itemID)
	if err != nil {
		return err
	}
	if len(parents) != 1 {
		return ErrNotFound
	}
	if division, _ := numeric(parents[0]["division_id"]); division != input.BusinessID || !recipeKind(kind, parents[0]["kind"]) {
		return ErrNotFound
	}
	outlet, _ := numeric(parents[0]["outlet_id"])
	if err := s.authorization.Permit("catalog.manage", input.BusinessID, outlet)(ctx, user); err != nil {
		return ErrForbidden
	}
	if input.VariantID < 0 || input.Ingredients == nil || (input.VariantID == 0 && len(input.Ingredients) == 0) {
		return ErrInvalid
	}
	if kind == models.Retail && (len(input.Ingredients) > 1 || (len(input.Ingredients) == 1 && !isOne(input.Ingredients[0].Quantity))) {
		return ErrInvalid
	}
	ingredients := slices.Clone(input.Ingredients)
	slices.SortFunc(ingredients, func(a, b repositories.RecipeIngredient) int {
		return cmp.Compare(a.StockItemID, b.StockItemID)
	})
	var previous int64
	for _, ingredient := range ingredients {
		if ingredient.StockItemID <= 0 || ingredient.StockItemID == previous ||
			!recipeQuantity.MatchString(ingredient.Quantity) || strings.Trim(ingredient.Quantity, "0.") == "" {
			return ErrInvalid
		}
		previous = ingredient.StockItemID
	}
	err = s.store.SaveRecipe(ctx, itemID, input.BusinessID, input.VariantID, ingredients)
	switch {
	case errors.Is(err, repositories.ErrMasterRowMissing):
		return ErrNotFound
	case errors.Is(err, repositories.ErrRecipeStockItem):
		return ErrInvalid
	default:
		return err
	}
}
