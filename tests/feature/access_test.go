package feature_test

import (
	"net/url"
	"regexp"
	"strconv"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestEmailOTPLogsInOnlyOnce(t *testing.T) {
	client := tests.New(t)
	user := testUser(t, client, models.SuperAdmin, true)
	emails := mailtest.New(client)
	client.Post("/login/otp", url.Values{"email": {user.Email}}).AssertRedirect("/login?sent=1")
	if len(emails.Emails()) != 1 {
		t.Fatalf("expected one OTP email, got %d", len(emails.Emails()))
	}
	code := otpCode.FindString(emails.Emails()[0].Text)
	if code == "" {
		t.Fatal("OTP missing from email")
	}
	client.Post("/login", url.Values{"email": {user.Email}, "otp": {code}}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {user.Email}, "otp": {code}}).AssertInvalid("otp")
}

func TestPasswordLoginAcceptsActiveUserAndRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := testUser(t, client, models.SuperAdmin, true)
	password, err := hash.Make(client.Context(), "admin123")
	if err != nil {
		t.Fatal(err)
	}
	user.Password = password
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.Post("/login/password", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")
	client.Post("/login/password", url.Values{"email": {user.Email}, "password": {"admin123"}}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	user.IsActive = false
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.Post("/login/password", url.Values{"email": {user.Email}, "password": {"admin123"}}).AssertInvalid("email")
}

func TestAdminCannotCreateBusinessOutsidePlatformRole(t *testing.T) {
	client := tests.New(t)
	admin := testUser(t, client, models.Admin, true)
	client.ActingAs(&admin).Post("/businesses", url.Values{"name": {"Other"}}).AssertForbidden()
}

func TestAdminCannotSelectUnassignedBusiness(t *testing.T) {
	client := tests.New(t)
	admin := testUser(t, client, models.Admin, true)
	business := models.Business{Name: "Other", IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/dashboard?business_id=" + strconv.FormatInt(business.ID, 10)).AssertNotFound()
}

func TestAdminCannotAssignStaffToAnotherBusinessOutlet(t *testing.T) {
	client := tests.New(t)
	admin := testUser(t, client, models.Admin, true)
	first := models.Business{Name: "First", IsActive: true}
	second := models.Business{Name: "Second", IsActive: true}
	for _, b := range []*models.Business{&first, &second} {
		if err := model.Create(client.Context(), b); err != nil {
			t.Fatal(err)
		}
	}
	membership := models.BusinessAssignment(admin.ID, first.ID)
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}
	foreignOutlet := models.Outlet{BusinessID: second.ID, Name: "Other outlet", IsActive: true}
	if err := model.Create(client.Context(), &foreignOutlet); err != nil {
		t.Fatal(err)
	}
	staffRole, err := model.Query[models.Role]().Where("slug", "=", models.Cashier).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Post("/staff", url.Values{
		"business_id": {strconv.FormatInt(first.ID, 10)},
		"outlet_id":   {strconv.FormatInt(foreignOutlet.ID, 10)},
		"name":        {"New Staff"}, "email": {"new-staff@example.com"}, "role_id": {strconv.FormatInt(staffRole.ID, 10)},
	}).AssertNotFound()
	exists, err := model.Query[models.User]().Where("email", "=", "new-staff@example.com").Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("staff account created for another business outlet")
	}
}

func TestStaffHasOnlyOneAssignment(t *testing.T) {
	client := tests.New(t)
	staff := testUser(t, client, models.Staff, false)
	business := models.Business{Name: "Shop", IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	one := models.Outlet{BusinessID: business.ID, Name: "One", IsActive: true}
	two := models.Outlet{BusinessID: business.ID, Name: "Two", IsActive: true}
	for _, o := range []*models.Outlet{&one, &two} {
		if err := model.Create(client.Context(), o); err != nil {
			t.Fatal(err)
		}
	}
	first := models.OutletAssignment(staff.ID, business.ID, one.ID, true)
	second := models.OutletAssignment(staff.ID, business.ID, two.ID, true)
	if err := model.Create(client.Context(), &first); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &second); err == nil {
		t.Fatal("second staff assignment was accepted")
	}
}

func TestRolePermissionChangesApplyOnNextRequest(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	admin := testUser(t, client, models.Admin, true)
	business := models.Business{Name: "Shop", IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	membership := models.BusinessAssignment(admin.ID, business.ID)
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}
	outletForm := url.Values{"business_id": {strconv.FormatInt(business.ID, 10)}, "name": {"New outlet"}}
	role, err := model.Query[models.Role]().Where("slug", "=", models.Admin).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	permission, err := model.Query[models.Permission]().Where("slug", "=", "outlet.create").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Put("/roles/"+strconv.FormatInt(role.ID, 10), url.Values{"name": {role.Name}, "permission_ids[]": withoutPermission(t, client, role.ID, permission.ID)}).AssertRedirect("/roles")
	allowed, err := services.From(client.Context()).Authorization.HasPermission(client.Context(), &admin, "outlet.create")
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("permission revocation did not take effect")
	}
	client.ActingAs(&admin).Post("/outlets", outletForm).AssertNotFound()
	client.ActingAs(&super).Put("/roles/"+strconv.FormatInt(role.ID, 10), url.Values{"name": {role.Name}, "permission_ids[]": append(withoutPermission(t, client, role.ID, permission.ID), strconv.FormatInt(permission.ID, 10))}).AssertRedirect("/roles")
	allowed, err = services.From(client.Context()).Authorization.HasPermission(client.Context(), &admin, "outlet.create")
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("permission grant did not take effect")
	}
	client.ActingAs(&admin).Post("/outlets", outletForm).AssertRedirect("/dashboard")
	client.ActingAs(&super).Put("/roles/"+strconv.FormatInt(super.RoleID, 10), url.Values{"name": {"Super"}}).AssertForbidden()
}

func TestAdminNeedsExplicitOutletAssignment(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	admin := testUser(t, client, models.Admin, true)
	business := models.Business{Name: "Shop", IsActive: true}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Name: "Store", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	membership := models.BusinessAssignment(admin.ID, business.ID)
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().Where("slug", "=", models.Cashier).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"business_id": {strconv.FormatInt(business.ID, 10)}, "outlet_id": {strconv.FormatInt(outlet.ID, 10)}, "name": {"Cashier"}, "email": {"cashier@example.com"}, "role_id": {strconv.FormatInt(role.ID, 10)}}
	client.ActingAs(&admin).Post("/staff", form).AssertNotFound()
	client.ActingAs(&super).Post("/admin-outlets", url.Values{"email": {admin.Email}, "business_id": {strconv.FormatInt(business.ID, 10)}, "outlet_id": {strconv.FormatInt(outlet.ID, 10)}}).AssertRedirect("/users?business_id=" + strconv.FormatInt(business.ID, 10))
	client.ActingAs(&admin).Post("/staff", form).AssertRedirect("/users?business_id=" + strconv.FormatInt(business.ID, 10))
}

func TestCustomRoleCanBeDisabledAndCannotEscalateStaff(t *testing.T) {
	client := tests.New(t)
	super := testUser(t, client, models.SuperAdmin, true)
	permission, err := model.Query[models.Permission]().Where("slug", "=", "business.create").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).Post("/roles", url.Values{"name": {"Custom"}, "slug": {"custom"}, "permission_ids[]": {strconv.FormatInt(permission.ID, 10)}}).AssertRedirect("/roles")
	role, err := model.Query[models.Role]().Where("slug", "=", "custom").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	staff := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.RoleID = role.ID; u.IsAdmin = false; u.IsActive = true }))
	client.ActingAs(&staff).Post("/businesses", url.Values{"name": {"Forbidden"}, "kind": {models.Retail}}).AssertForbidden()
	client.ActingAs(&super).Put("/roles/"+strconv.FormatInt(role.ID, 10), url.Values{"name": {"Custom"}, "is_active": {"false"}, "permission_ids[]": {strconv.FormatInt(permission.ID, 10)}}).AssertRedirect("/roles")
	allowed, err := services.From(client.Context()).Authorization.HasPermission(client.Context(), &staff, "business.create")
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("inactive role retained permission")
	}
}

func withoutPermission(t *testing.T, client *laraveltest.Client, roleID, permissionID int64) []string {
	t.Helper()
	grants, err := model.Query[models.RolePermission]().Where("role_id", "=", roleID).Where("permission_id", "!=", permissionID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(grants))
	for _, grant := range grants {
		ids = append(ids, strconv.FormatInt(grant.PermissionID, 10))
	}
	return ids
}

var otpCode = regexp.MustCompile(`[0-9]{6}`)

func testUser(t *testing.T, client *laraveltest.Client, slug string, admin bool) models.User {
	t.Helper()
	role, err := model.Query[models.Role]().Where("slug", "=", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.RoleID = role.ID; u.IsAdmin = admin; u.IsActive = true }))
}

func TestPasswordAttemptsAreLimitedAcrossSourceAddresses(t *testing.T) {
	client := tests.New(t)
	user := testUser(t, client, models.SuperAdmin, true)
	for i := 1; i <= 5; i++ {
		client.WithIP("192.0.2."+strconv.Itoa(i)).Post("/login/password", url.Values{
			"email": {user.Email}, "password": {"invalid"},
		}).AssertInvalid("email")
	}
	client.WithIP("192.0.2.6").Post("/login/password", url.Values{
		"email": {user.Email}, "password": {"invalid"},
	}).AssertStatus(429)
}
