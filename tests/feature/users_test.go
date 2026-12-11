package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

type teamFixture struct {
	business models.Business
	front    models.Outlet
	back     models.Outlet
	admin    models.User
	staff    models.User
	cashier  models.Role
	stock    models.Role
}

func newTeamFixture(t *testing.T, client *laraveltest.Client) teamFixture {
	t.Helper()
	ctx := client.Context()
	f := teamFixture{business: models.Business{Name: "Kopi", Kind: models.FoodBeverage, IsActive: true}}
	if err := model.Create(ctx, &f.business); err != nil {
		t.Fatal(err)
	}
	f.front = models.Outlet{BusinessID: f.business.ID, Name: "Depan", IsActive: true}
	f.back = models.Outlet{BusinessID: f.business.ID, Name: "Belakang", IsActive: true}
	for _, outlet := range []*models.Outlet{&f.front, &f.back} {
		if err := model.Create(ctx, outlet); err != nil {
			t.Fatal(err)
		}
	}
	f.admin = testUser(t, client, models.Admin, true)
	f.staff = testUser(t, client, models.Cashier, false)
	assignments := []models.UserAssignment{
		models.BusinessAssignment(f.admin.ID, f.business.ID),
		models.OutletAssignment(f.admin.ID, f.business.ID, f.front.ID, false),
		models.OutletAssignment(f.staff.ID, f.business.ID, f.front.ID, true),
	}
	for i := range assignments {
		if err := model.Create(ctx, &assignments[i]); err != nil {
			t.Fatal(err)
		}
	}
	var err error
	if f.cashier, err = model.Query[models.Role]().Where("slug", "=", models.Cashier).First(ctx); err != nil {
		t.Fatal(err)
	}
	if f.stock, err = model.Query[models.Role]().Where("slug", "=", "stock").First(ctx); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f teamFixture) usersURL() string {
	return "/users?business_id=" + strconv.FormatInt(f.business.ID, 10)
}

func (f teamFixture) staffForm(outlet models.Outlet, role models.Role, active string) url.Values {
	return url.Values{
		"business_id": {strconv.FormatInt(f.business.ID, 10)},
		"name":        {"Kasir Baru"},
		"email":       {"kasir-baru@example.com"},
		"role_id":     {strconv.FormatInt(role.ID, 10)},
		"outlet_id":   {strconv.FormatInt(outlet.ID, 10)},
		"is_active":   {active},
	}
}

func TestUsersPageListsDivisionTeamWithReadableLabels(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	f := newTeamFixture(t, client)

	page := client.ActingAs(&super).Get(f.usersURL()).AssertInertia("Users/Index")
	page.AssertProp("users.0.name", f.admin.Name).AssertProp("users.0.is_admin", true).AssertProp("users.0.outlets", []string{"Depan"})
	page.AssertProp("users.1.name", f.staff.Name).AssertProp("users.1.role_id_label", f.cashier.Name).AssertProp("users.1.outlet_id_label", "Depan")
	client.ActingAs(&super).Get("/dashboard?section=team&business_id=" + strconv.FormatInt(f.business.ID, 10)).AssertRedirect(f.usersURL())
}

func TestOutletAdminSeesOnlyStaffInAssignedOutlets(t *testing.T) {
	client := tests.New(t)
	f := newTeamFixture(t, client)
	other := testUser(t, client, models.Cashier, false)
	assignment := models.OutletAssignment(other.ID, f.business.ID, f.back.ID, true)
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&f.admin).Get(f.usersURL()).AssertInertia("Users/Index").
		AssertProp("users", []map[string]any{{
			"id": f.staff.ID, "name": f.staff.Name, "email": f.staff.Email, "role_id": f.cashier.ID, "role_id_label": f.cashier.Name, "role_slug": f.cashier.Slug,
			"is_admin": false, "is_active": true, "outlet_id": f.front.ID, "outlet_id_label": "Depan", "outlets": []string{}, "is_self": false,
		}})
	client.ActingAs(&f.staff).Get(f.usersURL()).AssertForbidden()
}

func TestSuperAdminUpdatesStaffRoleOutletAndStatus(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	f := newTeamFixture(t, client)

	client.ActingAs(&super).Put("/users/"+strconv.FormatInt(f.staff.ID, 10), f.staffForm(f.back, f.stock, "false")).AssertRedirect(f.usersURL())

	staff, err := model.Query[models.User]().Where("id", "=", f.staff.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if staff.Name != "Kasir Baru" || staff.Email != "kasir-baru@example.com" || staff.RoleID != f.stock.ID || staff.IsActive {
		t.Fatalf("staff not updated: %+v", staff)
	}
	moved, err := model.Query[models.UserAssignment]().Where("user_id", "=", f.staff.ID).Where("outlet_id", "=", f.back.ID).Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !moved {
		t.Fatal("staff outlet was not changed")
	}
}

func TestUserUpdateRejectsTakenEmailAndInvalidRole(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	f := newTeamFixture(t, client)
	path := "/users/" + strconv.FormatInt(f.staff.ID, 10)

	taken := f.staffForm(f.front, f.cashier, "true")
	taken.Set("email", f.admin.Email)
	client.ActingAs(&super).Put(path, taken).AssertInvalid("email")

	adminRole, err := model.Query[models.Role]().Where("slug", "=", models.Admin).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Put(path, f.staffForm(f.front, adminRole, "true")).AssertInvalid("role_id")
}

func TestOutletAdminCannotEditAdminsOrMoveStaffOutsideAssignedOutlets(t *testing.T) {
	client := tests.New(t)
	f := newTeamFixture(t, client)

	client.ActingAs(&f.admin).Put("/users/"+strconv.FormatInt(f.staff.ID, 10), f.staffForm(f.back, f.cashier, "true")).AssertForbidden()
	client.ActingAs(&f.admin).Put("/users/"+strconv.FormatInt(f.admin.ID, 10), f.staffForm(f.front, f.cashier, "true")).AssertNotFound()
	client.ActingAs(&f.admin).Put("/users/"+strconv.FormatInt(f.staff.ID, 10), f.staffForm(f.front, f.stock, "true")).AssertRedirect(f.usersURL())
}

func TestRoleFormsMapPermissionsOnCreateAndEdit(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	ctx := client.Context()
	view, err := model.Query[models.Permission]().Where("slug", "=", "catalog.view").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	report, err := model.Query[models.Permission]().Where("slug", "=", "report.view").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&super).Get("/roles/create").AssertInertia("Roles/Form").AssertPropMissing("role")
	client.ActingAs(&super).Post("/roles", url.Values{"name": {"Pengawas"}, "slug": {"pengawas"}, "permission_ids[]": {strconv.FormatInt(view.ID, 10)}}).AssertRedirect("/roles")
	client.ActingAs(&super).Post("/roles", url.Values{"name": {"Lain"}, "slug": {"pengawas"}}).AssertInvalid("slug")
	client.ActingAs(&super).Post("/roles", url.Values{"name": {"Spasi"}, "slug": {"kode salah"}}).AssertInvalid("slug")
	role, err := model.Query[models.Role]().Where("slug", "=", "pengawas").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertGrants(t, client, role.ID, view.ID)

	path := "/roles/" + strconv.FormatInt(role.ID, 10)
	client.ActingAs(&super).Get(path+"/edit").AssertInertia("Roles/Form").AssertProp("role.slug", "pengawas")
	client.ActingAs(&super).Put(path, url.Values{"name": {"Pengawas Toko"}, "is_active": {"true"}, "permission_ids[]": {strconv.FormatInt(report.ID, 10)}}).AssertRedirect("/roles")
	assertGrants(t, client, role.ID, report.ID)

	kitchen, err := model.Query[models.Role]().Where("slug", "=", models.Kitchen).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Put("/roles/"+strconv.FormatInt(kitchen.ID, 10), url.Values{"name": {"Renamed"}, "is_active": {"false"}, "permission_ids[]": {strconv.FormatInt(view.ID, 10)}}).AssertRedirect("/roles")
	kitchen, err = model.Query[models.Role]().Where("id", "=", kitchen.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if kitchen.Name == "Renamed" || !kitchen.IsActive {
		t.Fatal("system role name or status changed")
	}
	assertGrants(t, client, kitchen.ID, view.ID)
}

func assertGrants(t *testing.T, client *laraveltest.Client, roleID int64, want ...int64) {
	t.Helper()
	grants, err := model.Query[models.RolePermission]().Where("role_id", "=", roleID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]bool{}
	for _, grant := range grants {
		got[grant.PermissionID] = true
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d grants, got %d", len(want), len(got))
	}
	for _, id := range want {
		if !got[id] {
			t.Fatalf("permission %d not granted", id)
		}
	}
}
