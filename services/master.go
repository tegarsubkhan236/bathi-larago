package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"app/models"
	"app/repositories"
)

type MasterQuery struct {
	OutletID     int64  `json:"outlet_id"`
	BusinessID   int64  `json:"business_id"`
	Kind         string `json:"kind"`
	Search       string `json:"search"`
	Page         int    `json:"page"`
	ParentColumn string `json:"parent_column"`
	ParentID     int64  `json:"parent_id"`
}
type MasterTarget struct {
	Table, Kind              string
	ID, BusinessID, OutletID int64
}
type Master interface {
	UpdateRecipe(context.Context, *models.User, int64, RecipeInput) error
	UpdateModifiers(context.Context, *models.User, int64, ModifierInput) error
	MenuForm(context.Context, *models.User, int64, int64) (map[string]any, error)
	CreateMenu(context.Context, *models.User, MenuInput) (*MasterTarget, error)
	Index(context.Context, *models.User, string, MasterQuery) (map[string]any, error)
	Detail(context.Context, *models.User, string, int64, string, MasterQuery) (map[string]any, error)
	Save(context.Context, *models.User, string, string, MasterInput, bool) (*MasterTarget, error)
	Destroy(context.Context, *models.User, string, string, MasterQuery) (*MasterTarget, error)
}
type masterService struct {
	store         repositories.Master
	dashboard     Dashboard
	authorization Authorization
}

func NewMaster(store repositories.Master, dashboard Dashboard, authorization Authorization) Master {
	return &masterService{store, dashboard, authorization}
}

type resource struct {
	label, permission string
}

var resources = map[string]resource{
	"ms_suppliers":       {"Pemasok", "supplier.manage"},
	"ms_categories":      {"Kategori", "catalog.manage"},
	"ms_items":           {"Produk", "catalog.manage"},
	"ms_item_variants":   {"Varian", "catalog.manage"},
	"ms_stock_items":     {"Barang stok", "catalog.manage"},
	"ms_variant_prices":  {"Harga varian", "price.manage"},
	"ms_stock_locations": {"Lokasi stok", "stock.adjust"},
	"ms_cash_registers":  {"Mesin kas", "cash_register.manage"},
}

var parentTables = map[string]bool{
	"ms_suppliers": true, "ms_categories": true,
	"ms_items": true, "ms_stock_items": true, "ms_stock_locations": true,
	"ms_cash_registers": true,
}

// Children managed from their parent's detail page; they have no menu entry of their own.
var editableChildren = map[string]bool{"ms_item_variants": true, "ms_variant_prices": true}

var childTables = map[string]map[string]string{
	"ms_categories":    {"ms_items": "category_id"},
	"ms_items":         {"ms_item_variants": "item_id"},
	"ms_item_variants": {"ms_variant_prices": "variant_id"},
}

type MasterInput struct {
	OutletID     int64             `json:"outlet_id"`
	Values       map[string]string `json:"values"`
	BusinessID   int64             `json:"business_id"`
	Kind         string            `json:"kind"`
	ParentColumn string            `json:"parent_column"`
	ParentID     int64             `json:"parent_id"`
}

func selectMaster(table string) (resource, error) {
	res, ok := resources[table]
	if !ok || !(parentTables[table] || editableChildren[table]) {
		return resource{}, ErrNotFound
	}
	return res, nil
}

func (s *masterService) authorize(ctx context.Context, user *models.User, table string, res resource, businessID int64) error {
	if businessID == 0 {
		return ErrNotFound
	}
	super, err := s.authorization.IsSuperAdmin(ctx, user)
	if err != nil {
		return err
	}
	if super {
		return nil
	}
	allowed, err := s.authorization.HasPermission(ctx, user, res.permission)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func (s *masterService) allowedRow(ctx context.Context, user *models.User, res resource, owner ownership, selectedBusiness int64) (bool, error) {
	super, err := s.authorization.IsSuperAdmin(ctx, user)
	if err != nil {
		return false, err
	}
	if owner.businessID == 0 {
		return super, nil
	}
	if selectedBusiness != 0 && owner.businessID != selectedBusiness {
		return false, nil
	}
	if super {
		return true, nil
	}
	if user == nil {
		return false, nil
	}
	outletID := owner.outletID
	if !user.IsAdmin && outletID == 0 {
		outletID, err = s.store.AssignedOutlet(ctx, user.ID, owner.businessID)
		if err != nil {
			return false, nil
		}
	}
	return s.authorization.Permit(res.permission, owner.businessID, outletID)(ctx, user) == nil, nil
}

func (s *masterService) Index(ctx context.Context, user *models.User, table string, query MasterQuery) (map[string]any, error) {
	res, err := selectMaster(table)
	if err != nil {
		return nil, err
	}
	kind, err := s.resolveKind(ctx, query.BusinessID, query.Kind)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.authorizeOutlet(ctx, user, table, res, query.BusinessID, query.OutletID, false); err != nil {
		return nil, err
	}
	cols, err := s.store.Metadata(ctx, table)
	if err != nil {
		return nil, err
	}
	if len(cols) == 0 {
		return nil, ErrNotFound
	}
	parentColumn := ""
	for _, col := range cols {
		if col.Name == query.ParentColumn && col.Reference != "" {
			parentColumn = col.Name
		}
	}
	rows, err := s.store.List(ctx, table, cols, query.BusinessID, query.OutletID, query.Search, parentColumn, query.ParentID)
	if err != nil {
		return nil, err
	}
	visible := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if query.OutletID != 0 {
			visible = append(visible, row)
			continue
		}
		owner, err := s.rowOwner(ctx, table, row, 0)
		if err != nil {
			return nil, err
		}
		allowed, err := s.allowedRow(ctx, user, res, owner, query.BusinessID)
		if err != nil {
			return nil, err
		}
		if allowed {
			visible = append(visible, row)
		}
	}
	page := query.Page
	if page < 1 {
		page = 1
	}
	if page > 100000 {
		return nil, ErrInvalid
	}
	start := (page - 1) * 100
	if start > len(visible) {
		start = len(visible)
	}
	end := start + 100
	if end > len(visible) {
		end = len(visible)
	}
	pageRows := visible[start:end]
	if err := s.addLabels(ctx, cols, pageRows); err != nil {
		return nil, err
	}
	available, err := s.availableParents(ctx, user, query.BusinessID, query.OutletID)
	if err != nil {
		return nil, err
	}
	workspace, err := s.dashboard.View(ctx, user, query.BusinessID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"table": table, "title": res.label, "columns": cols, "rows": pageRows, "businessId": query.BusinessID, "outletId": query.OutletID, "kind": kind, "search": query.Search, "page": page, "total": len(visible), "available": available, "workspace": workspace, "mode": "index"}, nil
}

// addLabels stores the name of each referenced record under "<column>_label" so pages never show raw ids.
func (s *masterService) addLabels(ctx context.Context, cols []repositories.MasterColumn, rows []map[string]any) error {
	for _, col := range cols {
		if col.Reference == "" || col.Name == "business_id" || col.Name == "division_id" {
			continue
		}
		ids := []int64{}
		for _, row := range rows {
			if id, ok := numeric(row[col.Name]); ok {
				ids = append(ids, id)
			}
		}
		names, err := s.store.Labels(ctx, col.Reference, ids)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if id, ok := numeric(row[col.Name]); ok {
				row[col.Name+"_label"] = names[id]
			}
		}
	}
	return nil
}

func (s *masterService) resolveKind(ctx context.Context, businessID int64, requested string) (string, error) {
	if businessID == 0 {
		if requested == "retail" {
			return "retail", nil
		}
		return "food_beverage", nil
	}
	kind, err := s.store.Kind(ctx, businessID)
	if err != nil || (requested != "" && requested != kind) {
		return "", fmt.Errorf("business kind mismatch")
	}
	return kind, nil
}

type detailSection struct {
	Table string           `json:"table"`
	Label string           `json:"label"`
	Rows  []map[string]any `json:"rows"`
}

func (s *masterService) Detail(ctx context.Context, user *models.User, table string, id int64, mode string, query MasterQuery) (map[string]any, error) {
	res, err := selectMaster(table)
	if err != nil {
		return nil, err
	}
	kind, err := s.resolveKind(ctx, query.BusinessID, query.Kind)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.authorizeOutlet(ctx, user, table, res, query.BusinessID, query.OutletID, mode != "show"); err != nil {
		return nil, err
	}
	cols, err := s.store.Metadata(ctx, table)
	if err != nil {
		return nil, err
	}
	var row map[string]any
	sections := []detailSection{}
	categoryName := ""
	var recipe *repositories.RecipeData
	var modifiers []repositories.ModifierGroup
	if mode != "create" {
		row, err = s.store.Find(ctx, table, cols, strconv.FormatInt(id, 10))
		if err != nil {
			return nil, ErrNotFound
		}
		if err := s.checkOutletRow(ctx, table, id, query.OutletID); err != nil {
			return nil, err
		}
		if table == "ms_items" && query.BusinessID != 0 {
			assigned, err := s.store.ItemInDivision(ctx, id, query.BusinessID)
			if err != nil {
				return nil, err
			}
			if !assigned {
				return nil, ErrNotFound
			}
		}
		if query.OutletID == 0 {
			owner, err := s.rowOwner(ctx, table, row, 0)
			if err != nil {
				return nil, err
			}
			allowed, err := s.allowedRow(ctx, user, res, owner, query.BusinessID)
			if err != nil {
				return nil, err
			}
			if !allowed {
				return nil, ErrNotFound
			}
		}
		if mode == "show" {
			sections, err = s.loadChildSections(ctx, user, table, id, query.BusinessID, query.OutletID, 0)
			if err != nil {
				return nil, err
			}
			if table == "ms_items" {
				if query.BusinessID > 0 && recipeKind(kind, row["kind"]) {
					outlet, _ := numeric(row["outlet_id"])
					if s.authorization.Permit("catalog.manage", query.BusinessID, outlet)(ctx, user) == nil {
						data, err := s.store.Recipe(ctx, id)
						if err != nil {
							return nil, err
						}
						recipe = &data
					}
				}
				if kind == models.FoodBeverage && row["kind"] == "MENU" {
					if modifiers, err = s.store.Modifiers(ctx, id); err != nil {
						return nil, err
					}
				}
				if categoryID, ok := numeric(row["category_id"]); ok {
					categoryName, err = s.store.CategoryName(ctx, categoryID)
					if err != nil {
						return nil, err
					}
				}
			}
		}
	}
	if row != nil {
		if err := s.addLabels(ctx, cols, []map[string]any{row}); err != nil {
			return nil, err
		}
	}
	workspace, err := s.dashboard.View(ctx, user, query.BusinessID)
	if err != nil {
		return nil, err
	}
	available, err := s.availableParents(ctx, user, query.BusinessID, query.OutletID)
	if err != nil {
		return nil, err
	}
	props := map[string]any{"table": table, "title": res.label, "columns": cols, "row": row, "sections": sections, "categoryName": categoryName, "recipe": recipe, "modifiers": modifiers, "businessId": query.BusinessID, "outletId": query.OutletID, "kind": kind, "workspace": workspace, "available": available, "mode": mode, "rows": []map[string]any{}, "page": 1, "total": 0, "search": ""}
	if table == "ms_items" && (mode == "create" || mode == "edit") {
		categories, err := s.store.Categories(ctx, query.BusinessID, query.OutletID)
		if err != nil {
			return nil, fmt.Errorf("load product categories: %w", err)
		}
		props["categories"] = categories
	}
	return props, nil
}

func (s *masterService) loadChildSections(ctx context.Context, user *models.User, table string, id, businessID, outletID int64, depth int) ([]detailSection, error) {
	if depth > 2 {
		return nil, nil
	}
	sections := []detailSection{}
	names := make([]string, 0, len(childTables[table]))
	for child := range childTables[table] {
		names = append(names, child)
	}
	sort.Strings(names)
	for _, child := range names {
		if outletID != 0 {
			err := s.authorizeOutlet(ctx, user, child, resources[child], businessID, outletID, false)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
		}
		fk := childTables[table][child]
		rows, err := s.store.Children(ctx, child, fk, id, businessID, outletID)
		if err != nil {
			return nil, err
		}
		visible := []map[string]any{}
		for _, row := range rows {
			if outletID == 0 {
				owner, err := s.rowOwner(ctx, child, row, 0)
				if err != nil {
					return nil, err
				}
				allowed, err := s.allowedRow(ctx, user, resources[child], owner, businessID)
				if err != nil {
					return nil, err
				}
				if !allowed {
					continue
				}
			}
			if childID, ok := numeric(row["id"]); ok && table != "ms_categories" {
				more, err := s.loadChildSections(ctx, user, child, childID, businessID, outletID, depth+1)
				if err != nil {
					return nil, err
				}
				if len(more) > 0 {
					row["_children"] = more
				}
			}
			visible = append(visible, row)
		}
		sections = append(sections, detailSection{child, resources[child].label, visible})
	}
	return sections, nil
}

func (s *masterService) availableParents(ctx context.Context, user *models.User, businessID, outletID int64) ([]string, error) {
	super, err := s.authorization.IsSuperAdmin(ctx, user)
	if err != nil {
		return nil, err
	}
	available := []string{}
	for name, res := range resources {
		if !parentTables[name] {
			continue
		}
		if outletID != 0 {
			err := s.authorizeOutlet(ctx, user, name, res, businessID, outletID, false)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
			available = append(available, name)
			continue
		}
		allowed := super
		if !super {
			allowed, err = s.authorization.HasPermission(ctx, user, res.permission)
			if err != nil {
				return nil, err
			}
		}
		if allowed {
			available = append(available, name)
		}
	}
	return available, nil
}

func (s *masterService) Save(ctx context.Context, user *models.User, table, key string, form MasterInput, updating bool) (*MasterTarget, error) {
	if table == "ms_variant_prices" && !updating && strings.Contains(form.Values["channel_code"], ",") {
		return s.saveChannelPrices(ctx, user, table, form)
	}
	res, err := selectMaster(table)
	if err != nil {
		return nil, err
	}
	cols, err := s.store.Metadata(ctx, table)
	if err != nil {
		return nil, err
	}
	if len(cols) == 0 {
		return nil, ErrNotFound
	}
	businessID := form.BusinessID
	kind, err := s.resolveKind(ctx, businessID, form.Kind)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.authorizeOutlet(ctx, user, table, res, businessID, form.OutletID, true); err != nil {
		return nil, err
	}
	if !updating && form.OutletID > 0 {
		if form.Values == nil {
			form.Values = make(map[string]string)
		}
		if err := s.fillCode(ctx, table, &form); err != nil {
			return nil, err
		}
	}
	values := map[string]any{}
	var existing map[string]any
	if updating {
		existing, err = s.store.Find(ctx, table, cols, key)
		if err != nil {
			return nil, ErrNotFound
		}
		if form.OutletID != 0 {
			id, _ := numeric(existing["id"])
			if err := s.checkOutletRow(ctx, table, id, form.OutletID); err != nil {
				return nil, err
			}
		}
		if table == "ms_items" && businessID != 0 {
			itemID, ok := numeric(existing["id"])
			if !ok {
				return nil, ErrNotFound
			}
			assigned, err := s.store.ItemInDivision(ctx, itemID, businessID)
			if err != nil {
				return nil, err
			}
			if !assigned {
				return nil, ErrNotFound
			}
		}
		owner, err := s.rowOwner(ctx, table, existing, 0)
		if err != nil {
			return nil, err
		}
		allowed, err := s.allowedRow(ctx, user, res, owner, businessID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, ErrNotFound
		}
	}
	if form.OutletID != 0 {
		if form.Values == nil {
			form.Values = make(map[string]string)
		}
		form.Values["outlet_id"] = strconv.FormatInt(form.OutletID, 10)
		form.Values["division_id"] = strconv.FormatInt(businessID, 10)
	} else if businessID != 0 {
		if form.Values == nil {
			form.Values = make(map[string]string)
		}
		form.Values["division_id"] = strconv.FormatInt(businessID, 10)
	}
	for _, col := range cols {
		if col.Name == "business_id" {
			if !updating {
				values[col.Name] = businessID
			}
			continue
		}
		if col.Auto || col.Name == "created_at" || col.Name == "updated_at" || (updating && col.Primary) {
			continue
		}
		if updating && (col.Name == "outlet_id" || col.Name == "division_id") {
			if requested, present := form.Values[col.Name]; present {
				current, _ := numeric(existing[col.Name])
				if requested != strconv.FormatInt(current, 10) {
					return nil, ErrInvalid
				}
			}
			continue
		}
		value, present := form.Values[col.Name]
		if !present {
			if !updating && !col.Nullable && col.Default == nil {
				return nil, ErrInvalid
			}
			continue
		}
		if value == "" && !col.Nullable {
			if col.Default != nil && !updating {
				continue
			}
			return nil, ErrInvalid
		}
		if value != "" && !validValue(col, value) {
			return nil, ErrInvalid
		}
		if value == "" && col.Nullable {
			values[col.Name] = nil
		} else {
			values[col.Name] = value
		}
	}
	proposed := map[string]any{}
	for k, v := range existing {
		proposed[k] = v
	}
	for k, v := range values {
		proposed[k] = v
	}
	if table == "ms_stock_locations" && slices.Contains([]string{"1", "true"}, fmt.Sprint(proposed["is_sales_default"])) {
		if proposed["kind"] == "QUARANTINE" {
			return nil, ErrInvalid
		}
		if slices.Contains([]string{"0", "false"}, fmt.Sprint(proposed["active"])) {
			values["is_sales_default"] = "0"
		}
	}
	owner, err := s.rowOwner(ctx, table, proposed, 0)
	if err != nil {
		return nil, ErrInvalid
	}
	allowed, err := s.allowedRow(ctx, user, res, owner, businessID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrForbidden
	}
	var savedID int64
	if updating {
		savedID, err = strconv.ParseInt(key, 10, 64)
		if err != nil {
			return nil, ErrNotFound
		}
		err = s.store.Change(ctx, table, cols, key, values)
	} else {
		savedID, err = s.store.Insert(ctx, table, values)
	}
	if repositories.IsDuplicate(err) {
		return nil, ErrInvalid
	}
	if err != nil {
		return nil, err
	}
	return &MasterTarget{Table: table, ID: savedID, BusinessID: businessID, OutletID: form.OutletID, Kind: kind}, nil
}

func validValue(col repositories.MasterColumn, value string) bool {
	switch col.Type {
	case "bigint", "int", "smallint", "tinyint":
		_, err := strconv.ParseInt(value, 10, 64)
		return err == nil
	case "decimal":
		_, ok := new(big.Rat).SetString(value)
		return ok
	case "date":
		_, err := time.Parse("2006-01-02", value)
		return err == nil
	case "datetime", "timestamp":
		for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
			if _, err := time.Parse(layout, value); err == nil {
				return true
			}
		}
		return false
	}
	return true
}

func (s *masterService) Destroy(ctx context.Context, user *models.User, table, key string, query MasterQuery) (*MasterTarget, error) {
	res, err := selectMaster(table)
	if err != nil {
		return nil, err
	}
	kind, err := s.resolveKind(ctx, query.BusinessID, query.Kind)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.authorizeOutlet(ctx, user, table, res, query.BusinessID, query.OutletID, true); err != nil {
		return nil, err
	}
	cols, err := s.store.Metadata(ctx, table)
	if err != nil {
		return nil, err
	}
	row, err := s.store.Find(ctx, table, cols, key)
	if err != nil {
		return nil, ErrNotFound
	}
	if query.OutletID != 0 {
		id, _ := numeric(row["id"])
		if err := s.checkOutletRow(ctx, table, id, query.OutletID); err != nil {
			return nil, err
		}
	}
	if table == "ms_items" && query.BusinessID != 0 {
		itemID, ok := numeric(row["id"])
		if !ok {
			return nil, ErrNotFound
		}
		assigned, err := s.store.ItemInDivision(ctx, itemID, query.BusinessID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrNotFound
		}
	}
	owner, err := s.rowOwner(ctx, table, row, 0)
	if err != nil {
		return nil, err
	}
	allowed, err := s.allowedRow(ctx, user, res, owner, query.BusinessID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrNotFound
	}
	err = s.store.Remove(ctx, table, cols, key)
	if errors.Is(err, repositories.ErrMasterRowMissing) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &MasterTarget{Table: table, BusinessID: query.BusinessID, OutletID: query.OutletID, Kind: kind}, nil
}

type ownership struct{ businessID, outletID int64 }

func (s *masterService) rowOwner(ctx context.Context, table string, row map[string]any, depth int) (ownership, error) {
	if depth > 5 {
		return ownership{}, fmt.Errorf("reference chain too deep")
	}
	owner := ownership{}
	if n, ok := numeric(row["business_id"]); ok {
		owner.businessID = n
	}
	if n, ok := numeric(row["outlet_id"]); ok {
		owner.outletID = n
	}
	if table == "ms_outlets" {
		owner.outletID, _ = numeric(row["id"])
	}
	if owner.outletID != 0 {
		businessID, err := s.store.OutletBusiness(ctx, owner.outletID)
		if err != nil {
			return owner, err
		}
		if owner.businessID != 0 && owner.businessID != businessID {
			return owner, fmt.Errorf("cross-business outlet")
		}
		owner.businessID = businessID
	}
	cols, err := s.store.Metadata(ctx, table)
	if err != nil {
		return owner, err
	}
	for _, col := range cols {
		if col.Reference == "" || col.Reference == "ms_divisions" || col.Reference == "ms_outlet_variants" || (col.Reference == "ms_outlets" && col.Name == "division_id") {
			continue
		}
		value := row[col.Name]
		if value == nil || value == "" {
			continue
		}
		id, ok := numeric(value)
		if !ok {
			return owner, fmt.Errorf("invalid reference %s (%T)", col.Name, value)
		}
		parents, err := s.store.Parent(ctx, col.Reference, id)
		if err != nil {
			return owner, err
		}
		if len(parents) == 0 {
			return owner, fmt.Errorf("missing reference %s", col.Name)
		}
		parent := ownership{}
		if col.Reference == table {
			parent.businessID, _ = numeric(parents[0]["business_id"])
		} else {
			parent, err = s.rowOwner(ctx, col.Reference, parents[0], depth+1)
		}
		if err != nil {
			return owner, err
		}
		if owner.businessID != 0 && parent.businessID != 0 && owner.businessID != parent.businessID {
			return owner, fmt.Errorf("cross-business reference")
		}
		if owner.outletID != 0 && parent.outletID != 0 && owner.outletID != parent.outletID {
			return owner, fmt.Errorf("cross-outlet reference")
		}
		if owner.businessID == 0 {
			owner.businessID = parent.businessID
		}
		if owner.outletID == 0 {
			owner.outletID = parent.outletID
		}
	}
	return owner, nil
}

func numeric(v any) (int64, bool) {
	switch value := v.(type) {
	case int64:
		return value, true
	case int:
		return int64(value), true
	case uint64:
		if value <= math.MaxInt64 {
			return int64(value), true
		}
	case uint32:
		return int64(value), true
	case uint16:
		return int64(value), true
	case uint8:
		return int64(value), true
	case uint:
		if uint64(value) <= math.MaxInt64 {
			return int64(value), true
		}
	case []byte:
		n, e := strconv.ParseInt(string(value), 10, 64)
		return n, e == nil
	case string:
		n, e := strconv.ParseInt(value, 10, 64)
		return n, e == nil
	}
	return 0, false
}
