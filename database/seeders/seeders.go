package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "demo-accounts", Run: demoAccounts},
	{Name: "demo-pos", Run: demoPOS},
}
