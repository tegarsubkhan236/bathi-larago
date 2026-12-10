package feature_test

import (
	"testing"

	"go.laravel.com/schema"

	"app/tests"
)

func TestModuleTablesUseConfiguredPrefixes(t *testing.T) {
	client := tests.New(t)
	for _, name := range []string{
		"cr_users", "cr_roles", "cr_permissions", "cr_role_permissions", "cr_login_otps", "cr_user_assignments",
		"ms_divisions", "ms_outlets",
		"bs_sessions", "bs_cache", "bs_cache_locks", "bs_jobs", "bs_failed_jobs", "bs_job_batches", "bs_job_batch_jobs",
	} {
		exists, err := schema.HasTable(client.Context(), name)
		if err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Errorf("expected %s to exist", name)
		}
	}
	for _, name := range []string{"users", "roles", "permissions", "role_permissions", "login_otps", "user_assignments", "businesses", "outlets", "ms_businesses", "ms_outlet_divisions"} {
		exists, err := schema.HasTable(client.Context(), name)
		if err != nil {
			t.Fatal(err)
		}
		if exists {
			t.Errorf("obsolete table %s still exists", name)
		}
	}
}
