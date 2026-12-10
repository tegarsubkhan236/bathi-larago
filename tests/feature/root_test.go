package feature_test

import (
	"testing"

	"app/tests"
)

func TestRootRedirectsToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}
