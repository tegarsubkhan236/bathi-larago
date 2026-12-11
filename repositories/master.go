package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"go.laravel.com/db"
)

var ErrMasterRowMissing = errors.New("master row missing")
var ErrRecipeStockItem = errors.New("recipe stock item missing")

type Master interface {
	Recipe(context.Context, int64) (RecipeData, error)
	SaveRecipe(context.Context, int64, int64, int64, []RecipeIngredient) error
	Modifiers(context.Context, int64) ([]ModifierGroup, error)
	SaveModifiers(context.Context, int64, int64, int64, []ModifierGroup) error
	MenuStockItems(context.Context, int64, int64) ([]MenuStockItem, error)
	TakenVariantCodes(context.Context, int64) ([]string, error)
	TakenCodes(context.Context, string, int64, string) ([]string, error)
	CreateMenu(context.Context, NewMenu) (int64, error)
	Metadata(context.Context, string) ([]MasterColumn, error)
	Kind(context.Context, int64) (string, error)
	AssignedOutlet(context.Context, int64, int64) (int64, error)
	OutletBusiness(context.Context, int64) (int64, error)
	ItemInDivision(context.Context, int64, int64) (bool, error)
	List(context.Context, string, []MasterColumn, int64, int64, string, string, int64) ([]map[string]any, error)
	Find(context.Context, string, []MasterColumn, string) (map[string]any, error)
	Parent(context.Context, string, int64) ([]map[string]any, error)
	Labels(context.Context, string, []int64) (map[int64]string, error)
	Children(context.Context, string, string, int64, int64, int64) ([]map[string]any, error)
	OutletContains(context.Context, string, int64, int64) (bool, error)
	CategoryName(context.Context, int64) (string, error)
	Categories(context.Context, int64, int64) ([]MasterCategory, error)
	Insert(context.Context, string, map[string]any) (int64, error)
	Change(context.Context, string, []MasterColumn, string, map[string]any) error
	Remove(context.Context, string, []MasterColumn, string) error
}
type MasterDB struct{}

// MasterCategory identifies an active category owned by one outlet.
type MasterCategory struct {
	ID       int64  `json:"id"`
	OutletID int64  `db:"outlet_id" json:"outletId"`
	Name     string `json:"name"`
	Code     string `json:"code"`
}

// Categories lists active categories of a division, or of a single outlet when outletID is set.
func (MasterDB) Categories(ctx context.Context, divisionID, outletID int64) ([]MasterCategory, error) {
	return db.Select[MasterCategory](ctx, "SELECT id, outlet_id, name, code FROM ms_categories WHERE active=1 AND division_id=? AND (?=0 OR outlet_id=?) ORDER BY name, code, id", divisionID, outletID, outletID)
}

type MasterColumn struct {
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Nullable  bool    `json:"nullable"`
	Primary   bool    `json:"primary"`
	Auto      bool    `json:"auto"`
	Default   *string `json:"default"`
	Reference string  `json:"reference"`
}

func (MasterDB) Metadata(ctx context.Context, table string) ([]MasterColumn, error) {
	rows, err := db.Select[struct {
		Name      string  `db:"COLUMN_NAME"`
		Type      string  `db:"DATA_TYPE"`
		Nullable  string  `db:"IS_NULLABLE"`
		ColumnKey string  `db:"COLUMN_KEY"`
		Extra     string  `db:"EXTRA"`
		Default   *string `db:"COLUMN_DEFAULT"`
		Reference *string `db:"REFERENCED_TABLE_NAME"`
	}](ctx, `SELECT DISTINCT c.COLUMN_NAME,c.DATA_TYPE,c.IS_NULLABLE,c.COLUMN_KEY,c.EXTRA,c.COLUMN_DEFAULT,k.REFERENCED_TABLE_NAME
	FROM information_schema.COLUMNS c LEFT JOIN information_schema.KEY_COLUMN_USAGE k ON k.TABLE_SCHEMA=c.TABLE_SCHEMA AND k.TABLE_NAME=c.TABLE_NAME AND k.COLUMN_NAME=c.COLUMN_NAME AND k.REFERENCED_TABLE_NAME IS NOT NULL AND k.REFERENCED_COLUMN_NAME='id'
	WHERE c.TABLE_SCHEMA=DATABASE() AND c.TABLE_NAME=? ORDER BY c.ORDINAL_POSITION`, table)
	if err != nil {
		return nil, err
	}
	cols := make([]MasterColumn, 0, len(rows))
	for _, row := range rows {
		if strings.Contains(row.Extra, "GENERATED") {
			continue
		}
		ref := ""
		if row.Reference != nil {
			ref = *row.Reference
		}
		cols = append(cols, MasterColumn{row.Name, row.Type, row.Nullable == "YES", row.ColumnKey == "PRI", strings.Contains(row.Extra, "auto_increment"), row.Default, ref})
	}
	return cols, nil
}

func (MasterDB) List(ctx context.Context, table string, cols []MasterColumn, businessID, outletID int64, search, parentColumn string, parentID int64) ([]map[string]any, error) {
	statement := "SELECT * FROM `" + table + "`"
	args := []any{}
	where := []string{}
	if outletID != 0 {
		clause, values := masterOutletScope(table, outletID)
		where = append(where, clause)
		args = append(args, values...)
	}
	for _, col := range cols {
		if (col.Name == "business_id" || col.Name == "division_id") && businessID != 0 {
			where = append(where, "`"+col.Name+"`=?")
			args = append(args, businessID)
		}
	}
	if search != "" {
		searchParts := []string{}
		for _, col := range cols {
			if col.Type == "varchar" || col.Type == "char" || col.Type == "text" {
				searchParts = append(searchParts, "`"+col.Name+"` LIKE ?")
				args = append(args, "%"+search+"%")
			}
		}
		if len(searchParts) > 0 {
			where = append(where, "("+strings.Join(searchParts, " OR ")+")")
		}
	}
	if parentColumn != "" && parentID > 0 {
		where = append(where, "`"+parentColumn+"`=?")
		args = append(args, parentID)
	}
	if len(where) > 0 {
		statement += " WHERE " + strings.Join(where, " AND ")
	}
	statement += " ORDER BY 1"
	return scan(ctx, statement, args...)
}

func (MasterDB) Find(ctx context.Context, table string, cols []MasterColumn, raw string) (map[string]any, error) {
	where, args, err := keyWhere(cols, raw)
	if err != nil {
		return nil, err
	}
	rows, err := scan(ctx, "SELECT * FROM `"+table+"` WHERE "+where+" LIMIT 1", args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("not found")
	}
	return rows[0], nil
}
func keyWhere(cols []MasterColumn, raw string) (string, []any, error) {
	parts := strings.Split(raw, "~")
	keys := []string{}
	for _, col := range cols {
		if col.Primary {
			keys = append(keys, col.Name)
		}
	}
	if len(parts) != len(keys) || len(keys) == 0 {
		return "", nil, fmt.Errorf("invalid key")
	}
	where := make([]string, len(keys))
	args := make([]any, len(keys))
	for i, key := range keys {
		n, err := strconv.ParseInt(parts[i], 10, 64)
		if err != nil || n <= 0 {
			return "", nil, fmt.Errorf("invalid key")
		}
		where[i] = "`" + key + "`=?"
		args[i] = n
	}
	return strings.Join(where, " AND "), args, nil
}

func (MasterDB) ItemInDivision(ctx context.Context, itemID, divisionID int64) (bool, error) {
	count, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM ms_items WHERE id=? AND division_id=?", itemID, divisionID)
	return count > 0, err
}

func scan(ctx context.Context, statement string, args ...any) ([]map[string]any, error) {
	rows, err := db.From(ctx).QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := []map[string]any{}
	for rows.Next() {
		values := make([]any, len(names))
		targets := make([]any, len(names))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		item := map[string]any{}
		for i, name := range names {
			if bytes, ok := values[i].([]byte); ok {
				item[name] = string(bytes)
			} else {
				item[name] = values[i]
			}
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (MasterDB) Children(ctx context.Context, child, fk string, id, businessID, outletID int64) ([]map[string]any, error) {
	statement := "SELECT * FROM `" + child + "` WHERE `" + fk + "`=?"
	args := []any{id}
	if child == "ms_variant_prices" {
		statement = "SELECT ms_variant_prices.*, o.name AS outlet_name FROM ms_variant_prices JOIN ms_outlets o ON o.id=ms_variant_prices.outlet_id WHERE ms_variant_prices.variant_id=?"
	}
	if child == "ms_variant_prices" && businessID != 0 {
		statement += " AND division_id=?"
		args = append(args, businessID)
	}
	if outletID != 0 {
		clause, values := masterOutletScope(child, outletID)
		statement += " AND " + clause
		args = append(args, values...)
	} else if child == "ms_items" && businessID != 0 {
		statement += " AND division_id=?"
		args = append(args, businessID)
	}
	return scan(ctx, statement+" ORDER BY 1 LIMIT 100", args...)

}
func (MasterDB) Kind(ctx context.Context, id int64) (string, error) {
	return db.SelectOne[string](ctx, "SELECT kind FROM ms_divisions WHERE id=? AND is_active=1", id)
}
func (MasterDB) AssignedOutlet(ctx context.Context, user, business int64) (int64, error) {
	return db.SelectOne[int64](ctx, "SELECT outlet_id FROM cr_user_assignments WHERE user_id=? AND business_id=? AND outlet_id IS NOT NULL LIMIT 1", user, business)
}
func (MasterDB) OutletBusiness(ctx context.Context, id int64) (int64, error) {
	return db.SelectOne[int64](ctx, "SELECT business_id FROM ms_outlets WHERE id=?", id)
}
func (MasterDB) Parent(ctx context.Context, table string, id int64) ([]map[string]any, error) {
	return scan(ctx, "SELECT * FROM `"+table+"` WHERE id=? LIMIT 1", id)
}

// labelTables are the referenced tables whose rows have a human-readable name column.
var labelTables = map[string]bool{
	"ms_outlets": true, "ms_categories": true, "ms_items": true, "ms_item_variants": true,
	"ms_suppliers": true, "ms_stock_items": true, "ms_stock_locations": true, "ms_cash_registers": true,
}

// Labels maps record ids of a referenced table to the names shown instead of raw ids.
func (MasterDB) Labels(ctx context.Context, table string, ids []int64) (map[int64]string, error) {
	labels := map[int64]string{}
	if !labelTables[table] || len(ids) == 0 {
		return labels, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := scan(ctx, "SELECT id, name FROM `"+table+"` WHERE id IN ("+marks+")", args...)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if id, err := strconv.ParseInt(fmt.Sprint(row["id"]), 10, 64); err == nil {
			labels[id] = fmt.Sprint(row["name"])
		}
	}
	return labels, nil
}
func (MasterDB) CategoryName(ctx context.Context, id int64) (string, error) {
	rows, err := scan(ctx, "SELECT name FROM ms_categories WHERE id=?", id)
	if err != nil || len(rows) == 0 {
		return "", err
	}
	return fmt.Sprint(rows[0]["name"]), nil
}
func (MasterDB) Insert(ctx context.Context, table string, values map[string]any) (int64, error) {
	return withSalesDefault(ctx, table, values, func(ctx context.Context, values map[string]any) (int64, error) {
		return db.Table(table).InsertGetID(ctx, db.Values(values))
	})
}
func (MasterDB) Change(ctx context.Context, table string, cols []MasterColumn, key string, values map[string]any) error {
	_, args, err := keyWhere(cols, key)
	if err != nil {
		return err
	}
	q := db.Table(table)
	for _, c := range cols {
		if c.Primary {
			q = q.WhereEq(c.Name, args[0])
			args = args[1:]
		}
	}
	_, err = withSalesDefault(ctx, table, values, func(ctx context.Context, values map[string]any) (int64, error) {
		_, err := q.Update(ctx, db.Values(values))
		if err != nil {
			return 0, err
		}
		return strconv.ParseInt(key, 10, 64)
	})
	return err
}

// withSalesDefault writes a row and, when a stock location becomes its outlet's default sales
// location, moves the default to it in the same transaction so an outlet never has two.
func withSalesDefault(ctx context.Context, table string, values map[string]any, write func(context.Context, map[string]any) (int64, error)) (int64, error) {
	if table != "ms_stock_locations" || !isTruthy(values["is_sales_default"]) {
		return write(ctx, values)
	}
	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		pending := maps.Clone(values)
		pending["is_sales_default"] = false
		var err error
		if id, err = write(ctx, pending); err != nil {
			return err
		}
		if _, err = db.Exec(ctx, `UPDATE ms_stock_locations o JOIN ms_stock_locations x ON x.outlet_id=o.outlet_id
 SET o.is_sales_default=FALSE WHERE x.id=? AND o.id<>? AND o.is_sales_default`, id, id); err != nil {
			return err
		}
		_, err = db.Exec(ctx, "UPDATE ms_stock_locations SET is_sales_default=TRUE WHERE id=?", id)
		return err
	})
	return id, err
}

func isTruthy(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return v == "1" || v == "true"
	}
	return fmt.Sprint(value) == "1"
}
func (MasterDB) Remove(ctx context.Context, table string, cols []MasterColumn, key string) error {
	_, args, err := keyWhere(cols, key)
	if err != nil {
		return err
	}
	q := db.Table(table)
	for _, c := range cols {
		if c.Primary {
			q = q.WhereEq(c.Name, args[0])
			args = args[1:]
		}
	}
	for _, c := range cols {
		if c.Name == "is_active" || c.Name == "active" {
			retired := db.Values{c.Name: false}
			if table == "ms_stock_locations" {
				retired["is_sales_default"] = false
			}
			_, err = q.Update(ctx, retired)
			return err
		}
	}
	_, err = q.Delete(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrMasterRowMissing
	}
	return err
}
