package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_000001_add_user_access", Run: addUserAccess},
	{Name: "2026_12_05_000002_create_businesses", Run: createBusinesses},
	{Name: "2026_12_05_000003_create_outlets", Run: createOutlets},
	{Name: "2026_12_05_000004_create_admin_businesses", Run: createAdminBusinesses},
	{Name: "2026_12_05_000005_create_staff_assignments", Run: createStaffAssignments},
	{Name: "2026_12_05_000006_create_login_otps", Run: createLoginOTPs},
	{Name: "2026_12_06_000001_create_roles", Run: createRoles},
	{Name: "2026_12_06_000002_create_permissions", Run: createPermissions},
	{Name: "2026_12_06_000003_create_role_permissions", Run: createRolePermissions},
	{Name: "2026_12_06_000004_add_user_role", Run: addUserRole},
	{Name: "2026_12_06_000005_create_admin_outlets", Run: createAdminOutlets},
	{Name: "2026_12_06_000006_backfill_roles", Run: backfillRoles},
	{Name: "2026_12_06_000007_require_user_role", Run: requireUserRole},
	{Name: "2026_12_06_000008_drop_legacy_roles", Run: dropLegacyRoles},
	{Name: "2026_12_07_000001_create_user_assignments", Run: createUserAssignments},
	{Name: "2026_12_07_000002_copy_user_assignments", Run: copyUserAssignments},
	{Name: "2026_12_07_000003_drop_admin_outlets", Run: dropAdminOutlets},
	{Name: "2026_12_07_000004_drop_staff_assignments", Run: dropStaffAssignments},
	{Name: "2026_12_07_000005_drop_admin_businesses", Run: dropAdminBusinesses},
	{Name: "2026_12_08_000001_prefix_cr_users", Run: prefixTable("users", "cr_users"), NoTransaction: true},
	{Name: "2026_12_08_000002_prefix_ms_divisions", Run: prefixTable("businesses", "ms_divisions"), NoTransaction: true},
	{Name: "2026_12_08_000003_prefix_ms_outlets", Run: prefixTable("outlets", "ms_outlets"), NoTransaction: true},
	{Name: "2026_12_08_000004_prefix_cr_login_otps", Run: prefixTable("login_otps", "cr_login_otps"), NoTransaction: true},
	{Name: "2026_12_08_000005_prefix_cr_roles", Run: prefixTable("roles", "cr_roles"), NoTransaction: true},
	{Name: "2026_12_08_000006_prefix_cr_permissions", Run: prefixTable("permissions", "cr_permissions"), NoTransaction: true},
	{Name: "2026_12_08_000007_prefix_cr_role_permissions", Run: prefixTable("role_permissions", "cr_role_permissions"), NoTransaction: true},
	{Name: "2026_12_08_000008_prefix_cr_user_assignments", Run: prefixTable("user_assignments", "cr_user_assignments"), NoTransaction: true},
	{Name: "2026_12_08_000009_prefix_bs_sessions", Run: prefixTable("sessions", "bs_sessions"), NoTransaction: true},
	{Name: "2026_12_08_000010_prefix_bs_cache", Run: prefixTable("cache", "bs_cache"), NoTransaction: true},
	{Name: "2026_12_08_000011_prefix_bs_cache_locks", Run: prefixTable("cache_locks", "bs_cache_locks"), NoTransaction: true},
	{Name: "2026_12_08_000012_prefix_bs_jobs", Run: prefixTable("jobs", "bs_jobs"), NoTransaction: true},
	{Name: "2026_12_08_000013_prefix_bs_failed_jobs", Run: prefixTable("failed_jobs", "bs_failed_jobs"), NoTransaction: true},
	{Name: "2026_12_08_000014_prefix_bs_job_batches", Run: prefixTable("job_batches", "bs_job_batches"), NoTransaction: true},
	{Name: "2026_12_08_000015_prefix_bs_job_batch_jobs", Run: prefixTable("job_batch_jobs", "bs_job_batch_jobs"), NoTransaction: true},
	{Name: "2026_12_08_000016_seed_division_catalog", Run: seedDivisionCatalog},
}

func init() {
	All = append(All, posMigrations...)
	All = append(All, db.Migration{Name: "2026_12_09_000060_seed_pos_permissions", Run: seedPOSPermissions},
		db.Migration{Name: "2026_12_09_000061_index_payment_order_identity", Run: indexPaymentOrderIdentity, NoTransaction: true},
		db.Migration{Name: "2026_12_09_000062_enforce_refund_payment_order", Run: enforceRefundPaymentOrder, NoTransaction: true},
		db.Migration{Name: "2026_12_10_000001_add_modifier_option_stock", Run: addModifierOptionStock, NoTransaction: true},
		db.Migration{Name: "2026_12_10_000002_add_sales_default_location", Run: addSalesDefaultLocation, NoTransaction: true},
	)
}
