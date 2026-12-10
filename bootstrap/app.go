package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"

	"app/commands"
	"app/database/migrations"
	"app/database/seeders"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, _ *config.Env) {
			if cfg.App.Env == config.Production || cfg.App.Env == config.Staging {
				cfg.App.Debug = false
				cfg.Session.Secure = config.SecureAlways
				cfg.Session.HTTPOnly = true
			}
			cfg.Queue.Batches.Table = "bs_job_batches"
			cfg.Queue.Batches.JobsTable = "bs_job_batch_jobs"
		},
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views:    resources.Views,
		Services: laravel.BuildServices(services.New),

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Commands: commands.All,
	}
}
