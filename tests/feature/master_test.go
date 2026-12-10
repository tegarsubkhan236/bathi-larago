package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func outletFixture(t *testing.T, client *laraveltest.Client, name string, outlets int) (models.Business, []models.Outlet) {
	t.Helper()
	business := models.Business{Name: name, Kind: models.FoodBeverage, IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	list := make([]models.Outlet, outlets)
	for i := range list {
		list[i] = models.Outlet{BusinessID: business.ID, Name: fmt.Sprintf("%s %d", name, i+1), IsActive: true}
		if err := model.Create(client.Context(), &list[i]); err != nil {
			t.Fatal(err)
		}
	}
	return business, list
}

func idValue(value int64) []string { return []string{strconv.FormatInt(value, 10)} }

func TestMasterCatalogUsesOtimTables(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	business, outlets := outletFixture(t, client, "Cafe", 1)
	outlet := outlets[0]
	scope := fmt.Sprintf("business_id=%d&outlet_id=%d", business.ID, outlet.ID)
	client.ActingAs(&super).Get("/master/ms_items?" + scope).AssertInertia("Master/Index")
	client.ActingAs(&super).Get("/master/ms_products").AssertNotFound()
	client.ActingAs(&super).Get("/master/cr_users").AssertNotFound()
	client.ActingAs(&super).Post("/master/ms_categories", url.Values{
		"business_id": idValue(business.ID), "outlet_id": idValue(outlet.ID),
		"values[code]": {"FOOD"}, "values[name]": {"Food"},
	}).AssertInertia("Master/Index").AssertProp("mode", "show")
	client.AssertDatabaseHas("ms_categories", db.Values{"code": "FOOD", "name": "Food", "outlet_id": outlet.ID, "division_id": business.ID})
	client.ActingAs(&super).Get("/master/ms_items/create?"+scope).
		AssertInertia("Master/Index").
		AssertProp("categories.0.name", "Food").
		AssertProp("categories.0.code", "FOOD")
}

func TestMasterCatalogReadsSeededPOSReferences(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	ctx := client.Context()
	super, err := model.Query[models.User]().Where("email", "=", "superadmin@bathi.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	fnb, err := model.Query[models.Business]().Where("code", "=", "FNB").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mini, err := model.Query[models.Business]().Where("code", "=", "MINIMARKET").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"ms_suppliers", "ms_categories", "ms_items", "ms_stock_items", "ms_stock_locations", "ms_cash_registers"} {
		client.ActingAs(&super).Get("/master/" + table + "?business_id=" + strconv.FormatInt(fnb.ID, 10)).AssertInertia("Master/Index")
	}
	client.ActingAs(&super).Get("/master/ms_divisions?business_id=" + strconv.FormatInt(fnb.ID, 10)).AssertNotFound()
	for _, division := range []int64{fnb.ID, mini.ID} {
		want, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM ms_items WHERE division_id=?", division)
		if err != nil || want == 0 {
			t.Fatalf("seeded items for division %d = %d, %v", division, want, err)
		}
		client.ActingAs(&super).Get("/master/ms_items?business_id="+strconv.FormatInt(division, 10)).AssertInertia("Master/Index").AssertProp("total", int(want))
	}
	itemID, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE code=? AND division_id=? LIMIT 1", "DEMO-KOPI-SUSU", fnb.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get("/master/ms_items/"+strconv.FormatInt(itemID, 10)+"?business_id="+strconv.FormatInt(fnb.ID, 10)).AssertInertia("Master/Index").AssertProp("mode", "show").AssertProp("categoryName", "Minuman Kopi")
	client.ActingAs(&super).Get("/master/ms_items/" + strconv.FormatInt(itemID, 10) + "?business_id=" + strconv.FormatInt(mini.ID, 10)).AssertNotFound()
}

func TestMasterCatalogRequiresAssignmentForNonSuperAdmin(t *testing.T) {
	client := tests.New(t)
	admin := testUser(t, client, models.Admin, true)
	business, outlets := outletFixture(t, client, "Locked", 1)
	scope := fmt.Sprintf("business_id=%d&outlet_id=%d", business.ID, outlets[0].ID)
	client.ActingAs(&admin).Get("/master/ms_items?" + scope).AssertNotFound()
	client.ActingAs(&admin).Post("/master/ms_items", url.Values{
		"business_id": idValue(business.ID), "outlet_id": idValue(outlets[0].ID), "values[name]": {"Unsafe"},
	}).AssertNotFound()
	client.AssertDatabaseMissing("ms_items", db.Values{"name": "Unsafe"})
}

func TestOutletMasterDataIsScopedToAssignedOutlet(t *testing.T) {
	client := tests.New(t)
	staff := testUser(t, client, "supervisor", false)
	business := models.Business{Name: "Shop", IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	first := models.Outlet{BusinessID: business.ID, Name: "First", IsActive: true}
	second := models.Outlet{BusinessID: business.ID, Name: "Second", IsActive: true}
	for _, outlet := range []*models.Outlet{&first, &second} {
		if err := model.Create(client.Context(), outlet); err != nil {
			t.Fatal(err)
		}
	}
	assignment := models.OutletAssignment(staff.ID, business.ID, first.ID, true)
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatal(err)
	}
	divisionID := business.ID
	path := "/master/ms_stock_locations?business_id=" + strconv.FormatInt(business.ID, 10)
	client.ActingAs(&staff).Get(path).AssertInertia("Master/Index")
	client.ActingAs(&staff).Post("/master/ms_stock_locations", url.Values{
		"business_id": {strconv.FormatInt(business.ID, 10)}, "values[outlet_id]": {strconv.FormatInt(first.ID, 10)},
		"values[division_id]": {strconv.FormatInt(divisionID, 10)}, "values[code]": {"A"}, "values[name]": {"Stockroom"},
	}).AssertInertia("Master/Index").AssertProp("mode", "show")
	client.ActingAs(&staff).Post("/master/ms_stock_locations", url.Values{
		"business_id": {strconv.FormatInt(business.ID, 10)}, "values[outlet_id]": {strconv.FormatInt(second.ID, 10)},
		"values[division_id]": {strconv.FormatInt(divisionID, 10)}, "values[code]": {"B"}, "values[name]": {"Other"},
	}).AssertStatus(403)
	client.AssertDatabaseMissing("ms_stock_locations", db.Values{"outlet_id": second.ID, "code": "B"})
}

func TestMasterListPaginatesAfterOneHundredRows(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	business, outlets := outletFixture(t, client, "Many categories", 1)
	for i := 0; i < 101; i++ {
		if err := db.Table("ms_categories").Insert(client.Context(), db.Values{
			"outlet_id": outlets[0].ID, "division_id": business.ID,
			"code": fmt.Sprintf("CAT%03d", i), "name": fmt.Sprintf("Category %03d", i),
		}); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_categories?business_id=%d&outlet_id=%d&page=2", business.ID, outlets[0].ID)).
		AssertInertia("Master/Index").AssertProp("total", 101).AssertProp("rows.0.name", "Category 100")
}

func TestOutletsOwnTheirSuppliersCategoriesAndItems(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	business, outlets := outletFixture(t, client, "Chain", 2)
	first, second := outlets[0], outlets[1]
	create := func(outlet models.Outlet, table, code, name string) {
		client.ActingAs(&super).Post("/master/"+table, url.Values{
			"business_id": idValue(business.ID), "outlet_id": idValue(outlet.ID),
			"values[code]": {code}, "values[name]": {name}, "values[kind]": {"MENU"},
		}).AssertInertia("Master/Index").AssertProp("mode", "show")
	}
	for _, outlet := range outlets {
		create(outlet, "ms_suppliers", "SUP", "Pemasok "+outlet.Name)
		create(outlet, "ms_categories", "CAT", "Kategori "+outlet.Name)
		create(outlet, "ms_items", "ITEM", "Menu "+outlet.Name)
	}
	for _, table := range []string{"ms_suppliers", "ms_categories", "ms_items"} {
		count, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM "+table+" WHERE division_id=? AND code IN ('SUP','CAT','ITEM')", business.ID)
		if err != nil || count != 2 {
			t.Fatalf("%s rows = %d, %v; want one per outlet", table, count, err)
		}
		client.ActingAs(&super).Get(fmt.Sprintf("/master/%s?business_id=%d&outlet_id=%d", table, business.ID, first.ID)).
			AssertInertia("Master/Index").AssertProp("total", 1)
	}
	client.ActingAs(&super).Post("/master/ms_categories", url.Values{
		"business_id": idValue(business.ID), "outlet_id": idValue(first.ID),
		"values[code]": {"CAT"}, "values[name]": {"Duplikat"},
	}).AssertStatus(422)

	item, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE outlet_id=?", second.ID)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/master/ms_items/%d", item)
	client.ActingAs(&super).Get(fmt.Sprintf("%s?business_id=%d&outlet_id=%d", path, business.ID, first.ID)).AssertNotFound()
	client.ActingAs(&super).Put(path, url.Values{
		"business_id": idValue(business.ID), "outlet_id": idValue(first.ID), "values[name]": {"Dibajak"},
	}).AssertNotFound()
	client.ActingAs(&super).Put(path, url.Values{
		"business_id": idValue(business.ID), "outlet_id": idValue(second.ID), "values[name]": {"Menu Baru"},
	}).AssertInertia("Master/Index").AssertProp("row.name", "Menu Baru")
}

func TestOutletMasterManagementFollowsRoles(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("fixture-accounts")
	business, outlets := outletFixture(t, client, "Roles", 2)
	first, second := outlets[0], outlets[1]
	post := func(user *models.User, outlet models.Outlet, code string) *webtest.Response {
		return client.ActingAs(user).Post("/master/ms_categories", url.Values{
			"business_id": idValue(business.ID), "outlet_id": idValue(outlet.ID),
			"values[code]": {code}, "values[name]": {code},
		})
	}
	for _, slug := range []string{"supervisor", "admin"} {
		staff := testUser(t, client, slug, slug == "admin")
		assignment := models.OutletAssignment(staff.ID, business.ID, first.ID, true)
		if err := model.Create(ctx, &assignment); err != nil {
			t.Fatal(err)
		}
		if slug == "admin" {
			grant := models.BusinessAssignment(staff.ID, business.ID)
			if err := model.Create(ctx, &grant); err != nil {
				t.Fatal(err)
			}
		}
		post(&staff, first, "OWN-"+slug).AssertInertia("Master/Index").AssertProp("mode", "show")
		post(&staff, second, "FOREIGN-"+slug).AssertNotFound()
		client.AssertDatabaseMissing("ms_categories", db.Values{"code": "FOREIGN-" + slug})
	}
	cashier := testUser(t, client, models.Cashier, false)
	assignment := models.OutletAssignment(cashier.ID, business.ID, first.ID, true)
	if err := model.Create(ctx, &assignment); err != nil {
		t.Fatal(err)
	}
	post(&cashier, first, "CASHIER").AssertNotFound()
	client.AssertDatabaseMissing("ms_categories", db.Values{"code": "CASHIER"})
}

func TestFNBRecipeDeductsIngredientsAtCheckout(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	fixture, err := db.SelectOne[struct {
		DivisionID, OutletID, RegisterID, LocationID, StockItemID int64
	}](ctx, `SELECT r.division_id,r.outlet_id,r.id AS register_id,x.id AS location_id,s.id AS stock_item_id
		FROM ms_cash_registers r JOIN ms_stock_locations x ON x.outlet_id=r.outlet_id AND x.kind='KITCHEN'
		JOIN ms_stock_items s ON s.code='DEMO-BEANS' AND s.outlet_id=r.outlet_id WHERE r.code='FNB-01'`)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/master/ms_items", url.Values{
		"business_id": idValue(fixture.DivisionID), "outlet_id": idValue(fixture.OutletID),
		"values[code]": {"RECIPE-COFFEE"}, "values[name]": {"Kopi Resep"}, "values[kind]": {"MENU"},
	}).AssertInertia("Master/Index")
	item, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE code='RECIPE-COFFEE' AND outlet_id=?", fixture.OutletID)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/master/ms_items/%d", item)
	client.ActingAs(&super).PutJSON(path+"/recipe", map[string]any{
		"business_id": fixture.DivisionID, "outlet_id": fixture.OutletID, "variant_id": 0,
		"ingredients": []map[string]any{{"stockItemId": fixture.StockItemID, "quantity": "0.025"}},
	}).AssertInertia("Master/Index").AssertProp("recipe.components.0.quantity", "0.025000")
	variant, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_item_variants WHERE item_id=? AND track_stock=1", item)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Table("ms_variant_prices").Insert(ctx, db.Values{
		"outlet_id": fixture.OutletID, "division_id": fixture.DivisionID, "variant_id": variant,
		"channel_code": "DINE_IN", "valid_from": "2026-01-01 00:00:00", "amount": "10000",
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/transactions/cash-movements", url.Values{
		"business_id": idValue(fixture.DivisionID), "register_id": idValue(fixture.RegisterID), "action": {"open"}, "amount": {"0"},
	}).AssertInertia("Transactions/Operations")
	shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", fixture.RegisterID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/transactions/checkouts", url.Values{
		"business_id": idValue(fixture.DivisionID), "register_id": idValue(fixture.RegisterID), "shift_id": idValue(shift),
		"location_id": idValue(fixture.LocationID), "variant_id": idValue(variant), "code": {"RECIPE-SALE"},
		"channel": {"DINE_IN"}, "quantity": {"2"}, "method": {"CASH"}, "tendered": {"20000"},
	}).AssertInertia("Transactions/Index")
	client.AssertDatabaseHas("tr_stock_movements", db.Values{
		"location_id": fixture.LocationID, "stock_item_id": fixture.StockItemID, "source_type": "SALE", "quantity_delta": "-0.050000",
	})
}

func TestOutletMasterNavigationAndCatalogUseTheSelectedOutlet(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	ctx := client.Context()
	super := testUser(t, client, models.SuperAdmin, true)
	division, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_divisions WHERE code='FNB'")
	if err != nil {
		t.Fatal(err)
	}
	otherDivision, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_divisions WHERE code='MINIMARKET'")
	if err != nil {
		t.Fatal(err)
	}
	coffee, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_outlets WHERE business_id=?", division)
	if err != nil {
		t.Fatal(err)
	}
	coffeeItems, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM ms_items WHERE outlet_id=?", coffee)
	if err != nil || coffeeItems == 0 {
		t.Fatalf("coffee outlet items = %d, %v", coffeeItems, err)
	}
	rice := models.Outlet{BusinessID: division, Name: "A Fried Rice", IsActive: true}
	closed := models.Outlet{BusinessID: division, Name: "0 Closed Branch", IsActive: false}
	if err := model.Create(ctx, &rice); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO ms_outlets(business_id,name,is_active) VALUES(?,?,0)", closed.BusinessID, closed.Name); err != nil {
		t.Fatal(err)
	}
	closedID, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_outlets WHERE name=?", closed.Name)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&super).Get("/dashboard").AssertInertia("Dashboard").
		AssertProp("navigationOutlets.0.id", rice.ID).AssertProp("navigationOutlets.0.name", rice.Name).
		AssertProp("navigationOutlets.0.kind", "food_beverage")
	client.ActingAs(&super).Get("/roles").AssertInertia("Roles/Index").
		AssertProp("workspace.navigationOutlets.0.id", rice.ID)
	cashier, err := model.Query[models.User]().Where("email", "=", "cashier@bathi.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cashier).Get("/dashboard").AssertInertia("Dashboard").
		AssertProp("navigationOutlets.0.id", coffee)
	client.ActingAs(&cashier).Get(fmt.Sprintf("/master/ms_items?business_id=%d&outlet_id=%d", division, coffee)).AssertInertia("Master/Index").AssertProp("total", int(coffeeItems))
	client.ActingAs(&cashier).Get(fmt.Sprintf("/master/ms_items?business_id=%d&outlet_id=%d", division, rice.ID)).AssertNotFound()
	retailOutlet, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_outlets WHERE business_id=?", otherDivision)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_modifier_groups?business_id=%d&outlet_id=%d", otherDivision, retailOutlet)).AssertNotFound()
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_items?business_id=%d&outlet_id=%d", otherDivision, rice.ID)).AssertNotFound()
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_items?business_id=%d&outlet_id=%d", division, closedID)).AssertNotFound()
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_items?business_id=%d&outlet_id=invalid", division)).AssertStatus(400)

	query := fmt.Sprintf("?business_id=%d&outlet_id=%d", division, rice.ID)
	client.ActingAs(&super).Get("/master/ms_items"+query).AssertInertia("Master/Index").AssertProp("total", 0)
	coffeeItem, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE code='DEMO-KOPI-SUSU' AND outlet_id=?", coffee)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_items/%d%s", coffeeItem, query)).AssertNotFound()

	client.ActingAs(&super).Get("/master/ms_items/create"+query).AssertInertia("Master/Index").AssertProp("mode", "create")
	client.ActingAs(&super).Post("/master/ms_items", url.Values{
		"business_id": idValue(division), "outlet_id": idValue(rice.ID),
		"values[code]": {"FRIED-RICE"}, "values[name]": {"Nasi Goreng"}, "values[kind]": {"MENU"},
	}).AssertInertia("Master/Index")
	item, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE code='FRIED-RICE'")
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/master/ms_items/%d", item)
	client.ActingAs(&super).Get("/master/ms_items"+query).AssertInertia("Master/Index").
		AssertProp("total", 1).AssertProp("rows.0.name", "Nasi Goreng")
	client.ActingAs(&super).Get(fmt.Sprintf("%s?business_id=%d&outlet_id=%d", path, division, coffee)).AssertNotFound()
	client.ActingAs(&super).Get(path+"/edit"+query).AssertInertia("Master/Index").AssertProp("mode", "edit")
	client.ActingAs(&super).Put(path, url.Values{
		"business_id": idValue(division), "outlet_id": idValue(rice.ID), "values[name]": {"Nasi Goreng Spesial"},
	}).AssertInertia("Master/Index").AssertProp("row.name", "Nasi Goreng Spesial")
	client.ActingAs(&super).Get("/master/ms_modifier_groups" + query).AssertNotFound()

	client.ActingAs(&super).Post("/master/ms_stock_locations", url.Values{
		"business_id": idValue(division), "outlet_id": idValue(rice.ID),
		"values[outlet_id]": idValue(coffee), "values[code]": {"KITCHEN"}, "values[name]": {"Dapur Nasi Goreng"},
	}).AssertInertia("Master/Index").AssertProp("outletId", int(rice.ID)).
		AssertProp("row.name", "Dapur Nasi Goreng")
	client.ActingAs(&super).Get("/master/ms_stock_locations"+query).AssertInertia("Master/Index").
		AssertProp("total", 1).AssertProp("rows.0.name", "Dapur Nasi Goreng")
}

func TestHistoricalStockLocationCannotChangeOutlet(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	division := models.Business{Name: "Inventory", Kind: models.Retail, IsActive: true}
	if err := model.Create(ctx, &division); err != nil {
		t.Fatal(err)
	}
	first := models.Outlet{BusinessID: division.ID, Name: "First", IsActive: true}
	second := models.Outlet{BusinessID: division.ID, Name: "Second", IsActive: true}
	for _, outlet := range []*models.Outlet{&first, &second} {
		if err := model.Create(ctx, outlet); err != nil {
			t.Fatal(err)
		}
	}
	location, err := db.Table("ms_stock_locations").InsertGetID(ctx, db.Values{"outlet_id": first.ID, "division_id": division.ID, "code": "MAIN", "name": "Main"})
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/master/ms_stock_locations/%d", location)
	client.ActingAs(&super).Put(path, url.Values{
		"business_id":       {strconv.FormatInt(division.ID, 10)},
		"values[outlet_id]": {strconv.FormatInt(second.ID, 10)},
	}).AssertStatus(422)
	client.ActingAs(&super).Delete(fmt.Sprintf("%s?business_id=%d", path, division.ID)).AssertInertia("Master/Index")
	client.AssertDatabaseHas("ms_stock_locations", db.Values{"id": location, "outlet_id": first.ID, "active": false})
}

func TestOutletAddsVariantAndPriceToItsProduct(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	business, outlets := outletFixture(t, client, "Variants", 1)
	outlet := outlets[0]
	scope := url.Values{"business_id": idValue(business.ID), "outlet_id": idValue(outlet.ID)}
	with := func(values url.Values) url.Values {
		for key, value := range scope {
			values[key] = value
		}
		return values
	}
	client.ActingAs(&super).Post("/master/ms_items", with(url.Values{
		"values[code]": {"TEH"}, "values[name]": {"Teh"}, "values[kind]": {"RETAIL"},
	})).AssertInertia("Master/Index")
	item, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE code='TEH' AND outlet_id=?", outlet.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Get(fmt.Sprintf("/master/ms_item_variants/create?business_id=%d&outlet_id=%d&item_id=%d", business.ID, outlet.ID, item)).
		AssertInertia("Master/Index").AssertProp("mode", "create")
	client.ActingAs(&super).Post("/master/ms_item_variants", with(url.Values{
		"values[item_id]": idValue(item), "values[code]": {"BTL"}, "values[name]": {"Botol"}, "values[sku]": {"TEH-BTL"},
	})).AssertInertia("Master/Index").AssertProp("mode", "show")
	variant, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_item_variants WHERE item_id=? AND outlet_id=?", item, outlet.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/master/ms_variant_prices", with(url.Values{
		"values[variant_id]": idValue(variant), "values[channel_code]": {"WALK_IN"},
		"values[valid_from]": {"2026-01-01T00:00"}, "values[amount]": {"5000"},
	})).AssertInertia("Master/Index").AssertProp("mode", "show")
	client.AssertDatabaseHas("ms_variant_prices", db.Values{"variant_id": variant, "outlet_id": outlet.ID, "division_id": business.ID})
}

func TestRetailProductLinksOneStockItemAndSells(t *testing.T) {
	client := tests.New(t)
	client.Seed("fixture-accounts")
	client.Seed("fixture-pos")
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	row, err := db.SelectOne[struct{ DivisionID, OutletID, RegisterID, LocationID, StockItemID int64 }](ctx, `SELECT r.division_id,r.outlet_id,r.id AS register_id,x.id AS location_id,s.id AS stock_item_id
		FROM ms_cash_registers r JOIN ms_divisions d ON d.id=r.division_id AND d.code='MINIMARKET'
		JOIN ms_stock_items s ON s.code='DEMO-WATER' AND s.outlet_id=r.outlet_id
		JOIN (SELECT location_id,stock_item_id FROM tr_stock_movements GROUP BY location_id,stock_item_id HAVING SUM(quantity_delta)>=2) b ON b.stock_item_id=s.id
		JOIN ms_stock_locations x ON x.id=b.location_id LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	scope := url.Values{"business_id": idValue(row.DivisionID), "outlet_id": idValue(row.OutletID)}
	with := func(values url.Values) url.Values {
		for key, value := range scope {
			values[key] = value
		}
		return values
	}
	client.ActingAs(&super).Post("/master/ms_items", with(url.Values{
		"values[code]": {"NEW-WATER"}, "values[name]": {"Air Baru"}, "values[kind]": {"RETAIL"},
	})).AssertInertia("Master/Index")
	item, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_items WHERE code='NEW-WATER' AND outlet_id=?", row.OutletID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/master/ms_item_variants", with(url.Values{
		"values[item_id]": idValue(item), "values[code]": {"BTL"}, "values[name]": {"Botol"}, "values[sku]": {"NEW-WATER-BTL"},
	})).AssertInertia("Master/Index")
	variant, err := db.SelectOne[int64](ctx, "SELECT id FROM ms_item_variants WHERE item_id=?", item)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/master/ms_items/%d/recipe", item)
	body := func(quantity string) map[string]any {
		return map[string]any{
			"business_id": row.DivisionID, "outlet_id": row.OutletID, "variant_id": variant,
			"ingredients": []map[string]any{{"stockItemId": row.StockItemID, "quantity": quantity}},
		}
	}
	client.ActingAs(&super).PutJSON(path, body("2")).AssertInertia("Master/Index")
	client.AssertDatabaseMissing("ms_variant_components", db.Values{"variant_id": variant})
	client.ActingAs(&super).PutJSON(path, body("1")).AssertInertia("Master/Index")
	client.AssertDatabaseHas("ms_variant_components", db.Values{"variant_id": variant, "stock_item_id": row.StockItemID})
	if err := db.Table("ms_variant_prices").Insert(ctx, db.Values{
		"outlet_id": row.OutletID, "division_id": row.DivisionID, "variant_id": variant,
		"channel_code": "WALK_IN", "valid_from": "2026-01-01 00:00:00", "amount": "7000",
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/transactions/cash-movements", url.Values{
		"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "action": {"open"}, "amount": {"0"},
	}).AssertInertia("Transactions/Operations")
	shift, err := db.SelectOne[int64](ctx, "SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN'", row.RegisterID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/transactions/checkouts", url.Values{
		"business_id": idValue(row.DivisionID), "register_id": idValue(row.RegisterID), "shift_id": idValue(shift),
		"location_id": idValue(row.LocationID), "variant_id": idValue(variant), "code": {"NEW-WATER-SALE"},
		"channel": {"WALK_IN"}, "quantity": {"2"}, "method": {"CASH"}, "tendered": {"20000"},
	}).AssertInertia("Transactions/Index")
	client.AssertDatabaseHas("tr_stock_movements", db.Values{"location_id": row.LocationID, "stock_item_id": row.StockItemID, "source_type": "SALE", "quantity_delta": "-2.000000"})
}

func TestMasterRowsCarryReferencedNamesInsteadOfIDs(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	business, outlets := outletFixture(t, client, "Cafe", 1)
	outlet := outlets[0]
	scope := fmt.Sprintf("business_id=%d&outlet_id=%d", business.ID, outlet.ID)
	client.ActingAs(&super).Post("/master/ms_categories", url.Values{
		"business_id": idValue(business.ID), "outlet_id": idValue(outlet.ID),
		"values[code]": {"FOOD"}, "values[name]": {"Makanan"},
	}).AssertInertia("Master/Index")
	var category int64
	if err := db.From(client.Context()).QueryRowContext(client.Context(), "SELECT id FROM ms_categories WHERE code='FOOD'").Scan(&category); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/master/ms_items", url.Values{
		"business_id": idValue(business.ID), "outlet_id": idValue(outlet.ID),
		"values[code]": {"NASI"}, "values[name]": {"Nasi goreng"}, "values[kind]": {"MENU"},
		"values[category_id]": idValue(category),
	}).AssertInertia("Master/Index").AssertProp("row.category_id_label", "Makanan").AssertProp("row.outlet_id_label", outlet.Name)
	client.ActingAs(&super).Get("/master/ms_items?"+scope).
		AssertInertia("Master/Index").
		AssertProp("rows.0.category_id_label", "Makanan")
}
