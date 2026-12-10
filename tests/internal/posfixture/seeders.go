package posfixture

import laravel "go.laravel.com"

// All registers baseline fixtures used by transaction regression tests.
var All = []laravel.Seeder{
	{Name: "fixture-accounts", Run: demoAccounts},
	{Name: "fixture-pos", Run: demoPOS},
}
