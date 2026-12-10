package services

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"app/models"
	"app/repositories"
)

var menuChannels = []string{"WALK_IN", "DINE_IN", "TAKEAWAY", "DELIVERY"}

type MenuPriceInput struct {
	Channel string `json:"channel"`
	Amount  string `json:"amount"`
}

type MenuVariantInput struct {
	Name        string                          `json:"name"`
	Prices      []MenuPriceInput                `json:"prices"`
	Ingredients []repositories.RecipeIngredient `json:"ingredients"`
	Modifiers   []repositories.ModifierGroup    `json:"modifiers"`
}

// MenuStockItemInput is an ingredient created together with the menu; Ref is a negative id used by recipes.
type MenuStockItemInput struct {
	Ref  int64  `json:"ref"`
	Name string `json:"name"`
	Unit string `json:"unit"`
}

// MenuInput describes a whole F&B menu: product, variants, prices and recipes.
type MenuInput struct {
	BusinessID  int64                `json:"business_id"`
	OutletID    int64                `json:"outlet_id"`
	Name        string               `json:"name"`
	Code        string               `json:"code"`
	BrandName   string               `json:"brand_name"`
	CategoryID  int64                `json:"category_id"`
	NewCategory string               `json:"new_category"`
	StockItems  []MenuStockItemInput `json:"new_stock_items"`
	Variants    []MenuVariantInput   `json:"variants"`
}

var (
	menuAmount    = regexp.MustCompile(`^[0-9]{1,13}(\.[0-9]{1,2})?$`)
	codeSeparator = regexp.MustCompile(`[^A-Z0-9]+`)
)

func codeFrom(text, fallback string) string {
	code := strings.Trim(codeSeparator.ReplaceAllString(strings.ToUpper(strings.TrimSpace(text)), "-"), "-")
	if code == "" {
		code = fallback
	}
	if len(code) > 40 {
		code = strings.TrimRight(code[:40], "-")
	}
	return code
}

// uniqueCode appends -2, -3, ... until the code is not in taken.
func uniqueCode(base string, taken map[string]bool) string {
	code := base
	for n := 2; taken[code]; n++ {
		code = base + "-" + strconv.Itoa(n)
	}
	taken[code] = true
	return code
}

func (s *masterService) menuAccess(ctx context.Context, user *models.User, businessID, outletID int64) error {
	kind, err := s.resolveKind(ctx, businessID, "")
	if err != nil || businessID <= 0 || outletID <= 0 || kind != models.FoodBeverage {
		return ErrNotFound
	}
	owner, err := s.store.OutletBusiness(ctx, outletID)
	if err != nil || owner != businessID {
		return ErrNotFound
	}
	if err := s.authorization.Permit("catalog.manage", businessID, outletID)(ctx, user); err != nil {
		return ErrNotFound
	}
	return nil
}

// MenuForm loads what the one-page menu form needs. outletID may be 0 to let the user pick an outlet.
func (s *masterService) MenuForm(ctx context.Context, user *models.User, businessID, outletID int64) (map[string]any, error) {
	if outletID > 0 {
		if err := s.menuAccess(ctx, user, businessID, outletID); err != nil {
			return nil, err
		}
	} else {
		kind, err := s.resolveKind(ctx, businessID, "")
		if err != nil || businessID <= 0 || kind != models.FoodBeverage {
			return nil, ErrNotFound
		}
		if err := s.authorize(ctx, user, "ms_items", resources["ms_items"], businessID); err != nil {
			return nil, err
		}
	}
	categories, err := s.store.Categories(ctx, businessID, outletID)
	if err != nil {
		return nil, err
	}
	stockItems, err := s.store.MenuStockItems(ctx, businessID, outletID)
	if err != nil {
		return nil, err
	}
	workspace, err := s.dashboard.View(ctx, user, businessID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"businessId": businessID, "outletId": outletID, "kind": models.FoodBeverage,
		"categories": categories, "stockItems": stockItems, "workspace": workspace,
	}, nil
}

func (s *masterService) CreateMenu(ctx context.Context, user *models.User, input MenuInput) (*MasterTarget, error) {
	if err := s.menuAccess(ctx, user, input.BusinessID, input.OutletID); err != nil {
		return nil, err
	}
	menu, err := s.buildMenu(ctx, user, input)
	if err != nil {
		return nil, err
	}
	id, err := s.store.CreateMenu(ctx, menu)
	switch {
	case repositories.IsDuplicate(err), errors.Is(err, repositories.ErrRecipeStockItem):
		return nil, ErrInvalid
	case err != nil:
		return nil, err
	}
	return &MasterTarget{Table: "ms_items", ID: id, BusinessID: input.BusinessID, OutletID: input.OutletID, Kind: models.FoodBeverage}, nil
}

func (s *masterService) buildMenu(ctx context.Context, user *models.User, input MenuInput) (repositories.NewMenu, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 180 || len(input.Variants) == 0 || len(input.Variants) > 20 {
		return repositories.NewMenu{}, ErrInvalid
	}
	menu := repositories.NewMenu{
		OutletID: input.OutletID, DivisionID: input.BusinessID, Name: name,
		BrandName: strings.TrimSpace(input.BrandName), Active: true,
	}
	if len(menu.BrandName) > 120 {
		return menu, ErrInvalid
	}
	if err := s.menuCategory(ctx, input, &menu); err != nil {
		return menu, err
	}
	codes, err := s.store.TakenCodes(ctx, "ms_items", input.OutletID, "")
	if err != nil {
		return menu, err
	}
	taken := map[string]bool{}
	for _, code := range codes {
		taken[code] = true
	}
	if explicit := strings.TrimSpace(input.Code); explicit != "" {
		menu.Code = codeFrom(explicit, "")
		if menu.Code == "" || taken[menu.Code] {
			return menu, ErrInvalid
		}
	} else {
		menu.Code = uniqueCode(codeFrom(name, "MENU"), taken)
	}
	newRefs, err := s.menuStockItems(ctx, input, &menu)
	if err != nil {
		return menu, err
	}
	canPrice := s.authorization.Permit("price.manage", input.BusinessID, input.OutletID)(ctx, user) == nil
	variantCodes := map[string]bool{}
	for _, entry := range input.Variants {
		variant, err := buildMenuVariant(entry, len(input.Variants) == 1, variantCodes, newRefs)
		if err != nil {
			return menu, err
		}
		if len(variant.Prices) > 0 && !canPrice {
			return menu, ErrForbidden
		}
		menu.Variants = append(menu.Variants, variant)
	}
	return menu, nil
}

func (s *masterService) menuCategory(ctx context.Context, input MenuInput, menu *repositories.NewMenu) error {
	if name := strings.TrimSpace(input.NewCategory); name != "" {
		if len(name) > 120 {
			return ErrInvalid
		}
		codes, err := s.store.TakenCodes(ctx, "ms_categories", input.OutletID, "")
		if err != nil {
			return err
		}
		taken := map[string]bool{}
		for _, code := range codes {
			taken[code] = true
		}
		menu.CategoryName, menu.CategoryCode = name, uniqueCode(codeFrom(name, "KATEGORI"), taken)
		return nil
	}
	if input.CategoryID == 0 {
		return nil
	}
	categories, err := s.store.Categories(ctx, input.BusinessID, input.OutletID)
	if err != nil {
		return err
	}
	for _, category := range categories {
		if category.ID == input.CategoryID {
			menu.CategoryID = category.ID
			return nil
		}
	}
	return ErrInvalid
}

func buildMenuVariant(entry MenuVariantInput, single bool, taken map[string]bool, newRefs map[int64]bool) (repositories.NewMenuVariant, error) {
	name := strings.TrimSpace(entry.Name)
	if name == "" && single {
		name = "Default"
	}
	if name == "" || len(name) > 120 {
		return repositories.NewMenuVariant{}, ErrInvalid
	}
	variant := repositories.NewMenuVariant{Name: name, Code: uniqueCode(codeFrom(name, "VARIAN"), taken)}
	seenChannel := map[string]bool{}
	for _, price := range entry.Prices {
		if !slices.Contains(menuChannels, price.Channel) || seenChannel[price.Channel] || !menuAmount.MatchString(price.Amount) {
			return variant, ErrInvalid
		}
		seenChannel[price.Channel] = true
		variant.Prices = append(variant.Prices, repositories.MenuPrice{Channel: price.Channel, Amount: price.Amount})
	}
	seenStock := map[int64]bool{}
	for _, ingredient := range entry.Ingredients {
		if ingredient.StockItemID == 0 || (ingredient.StockItemID < 0 && !newRefs[ingredient.StockItemID]) || seenStock[ingredient.StockItemID] ||
			!recipeQuantity.MatchString(ingredient.Quantity) || strings.Trim(ingredient.Quantity, "0.") == "" {
			return variant, ErrInvalid
		}
		seenStock[ingredient.StockItemID] = true
		variant.Ingredients = append(variant.Ingredients, ingredient)
	}
	for _, group := range entry.Modifiers {
		if group.ID != 0 {
			return variant, ErrInvalid
		}
		for _, option := range group.Options {
			if option.ID != 0 {
				return variant, ErrInvalid
			}
		}
	}
	modifiers, err := cleanModifierGroups(entry.Modifiers, newRefs)
	if err != nil {
		return variant, err
	}
	variant.Modifiers = modifiers
	return variant, nil
}

var stockUnit = regexp.MustCompile(`^[A-Za-z]{1,20}$`)

// menuStockItems validates ingredients created with the menu and returns their refs.
func (s *masterService) menuStockItems(ctx context.Context, input MenuInput, menu *repositories.NewMenu) (map[int64]bool, error) {
	refs := map[int64]bool{}
	if len(input.StockItems) == 0 {
		return refs, nil
	}
	if len(input.StockItems) > 50 {
		return nil, ErrInvalid
	}
	codes, err := s.store.TakenCodes(ctx, "ms_stock_items", input.OutletID, "")
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	for _, code := range codes {
		taken[code] = true
	}
	for _, item := range input.StockItems {
		name := strings.TrimSpace(item.Name)
		if item.Ref >= 0 || refs[item.Ref] || name == "" || len(name) > 180 || !stockUnit.MatchString(item.Unit) {
			return nil, ErrInvalid
		}
		refs[item.Ref] = true
		menu.StockItems = append(menu.StockItems, repositories.NewStockItem{
			Ref: item.Ref, Name: name, Unit: strings.ToUpper(item.Unit), Code: uniqueCode(codeFrom(name, "BAHAN"), taken),
		})
	}
	return refs, nil
}

var autoCodeTables = map[string]string{
	"ms_items": "PRODUK", "ms_categories": "KATEGORI", "ms_stock_items": "BAHAN", "ms_item_variants": "VARIAN",
}

// fillCode generates a unique code from the name when a new row is saved without one.
func (s *masterService) fillCode(ctx context.Context, table string, form *MasterInput) error {
	fallback, ok := autoCodeTables[table]
	if !ok || strings.TrimSpace(form.Values["code"]) != "" || strings.TrimSpace(form.Values["name"]) == "" {
		return nil
	}
	var codes []string
	var err error
	if table == "ms_item_variants" {
		var itemID int64
		if itemID, err = strconv.ParseInt(form.Values["item_id"], 10, 64); err != nil {
			return ErrInvalid
		}
		codes, err = s.store.TakenVariantCodes(ctx, itemID)
	} else {
		codes, err = s.store.TakenCodes(ctx, table, form.OutletID, "")
	}
	if err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, code := range codes {
		taken[code] = true
	}
	form.Values["code"] = uniqueCode(codeFrom(form.Values["name"], fallback), taken)
	return nil
}

// saveChannelPrices saves one price row per purchase mode when the form lists several, e.g. "DINE_IN,TAKEAWAY".
func (s *masterService) saveChannelPrices(ctx context.Context, user *models.User, table string, form MasterInput) (*MasterTarget, error) {
	channels := strings.Split(form.Values["channel_code"], ",")
	seen := map[string]bool{}
	for _, channel := range channels {
		if !slices.Contains(menuChannels, channel) || seen[channel] {
			return nil, ErrInvalid
		}
		seen[channel] = true
	}
	var target *MasterTarget
	for _, channel := range channels {
		values := map[string]string{}
		for key, value := range form.Values {
			values[key] = value
		}
		values["channel_code"] = channel
		one := form
		one.Values = values
		var err error
		if target, err = s.Save(ctx, user, table, "", one, false); err != nil {
			return nil, err
		}
	}
	return target, nil
}
