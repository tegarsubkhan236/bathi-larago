package services

import (
	"context"
	"errors"
	"strings"

	"app/models"
	"app/repositories"
)

// ModifierInput replaces every modifier group of one variant of a menu item.
type ModifierInput struct {
	BusinessID int64                        `json:"business_id"`
	OutletID   int64                        `json:"outlet_id"`
	VariantID  int64                        `json:"variant_id"`
	Groups     []repositories.ModifierGroup `json:"groups"`
}

func (s *masterService) UpdateModifiers(ctx context.Context, user *models.User, itemID int64, input ModifierInput) error {
	kind, err := s.resolveKind(ctx, input.BusinessID, "")
	if err != nil || kind != models.FoodBeverage || itemID <= 0 || input.VariantID <= 0 {
		return ErrNotFound
	}
	parents, err := s.store.Parent(ctx, "ms_items", itemID)
	if err != nil {
		return err
	}
	if len(parents) != 1 {
		return ErrNotFound
	}
	if division, _ := numeric(parents[0]["division_id"]); division != input.BusinessID || parents[0]["kind"] != "MENU" {
		return ErrNotFound
	}
	outlet, _ := numeric(parents[0]["outlet_id"])
	if err := s.authorization.Permit("catalog.manage", input.BusinessID, outlet)(ctx, user); err != nil {
		return ErrForbidden
	}
	groups, err := cleanModifierGroups(input.Groups, nil)
	if err != nil {
		return err
	}
	err = s.store.SaveModifiers(ctx, itemID, input.BusinessID, input.VariantID, groups)
	switch {
	case errors.Is(err, repositories.ErrMasterRowMissing):
		return ErrNotFound
	case errors.Is(err, repositories.ErrRecipeStockItem), repositories.IsDuplicate(err):
		return ErrInvalid
	default:
		return err
	}
}

// cleanModifierGroups trims and checks groups and their options. newRefs lists the
// negative ids of stock items created in the same request; nil allows none.
func cleanModifierGroups(groups []repositories.ModifierGroup, newRefs map[int64]bool) ([]repositories.ModifierGroup, error) {
	if len(groups) > 20 {
		return nil, ErrInvalid
	}
	cleaned := make([]repositories.ModifierGroup, 0, len(groups))
	groupNames := map[string]bool{}
	for _, group := range groups {
		group.Name = strings.TrimSpace(group.Name)
		key := strings.ToLower(group.Name)
		if group.ID < 0 || group.Name == "" || len(group.Name) > 120 || groupNames[key] ||
			len(group.Options) == 0 || len(group.Options) > 50 ||
			group.Min < 0 || group.Max < 1 || group.Min > group.Max || group.Min > len(group.Options) {
			return nil, ErrInvalid
		}
		groupNames[key] = true
		if group.Max > len(group.Options) {
			group.Max = len(group.Options)
		}
		options := make([]repositories.ModifierOption, 0, len(group.Options))
		optionNames := map[string]bool{}
		for _, option := range group.Options {
			option.Name = strings.TrimSpace(option.Name)
			option.Quantity = strings.TrimSpace(option.Quantity)
			if option.Price == "" {
				option.Price = "0"
			}
			key := strings.ToLower(option.Name)
			if option.ID < 0 || option.Name == "" || len(option.Name) > 120 || optionNames[key] || !menuAmount.MatchString(option.Price) {
				return nil, ErrInvalid
			}
			optionNames[key] = true
			switch {
			case option.StockItemID == 0:
				option.Quantity = ""
			case option.StockItemID < 0 && !newRefs[option.StockItemID],
				!recipeQuantity.MatchString(option.Quantity), strings.Trim(option.Quantity, "0.") == "":
				return nil, ErrInvalid
			}
			option.StockName, option.StockUnit = "", ""
			options = append(options, option)
		}
		group.Options = options
		cleaned = append(cleaned, group)
	}
	return cleaned, nil
}
