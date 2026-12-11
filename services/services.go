package services

import (
	"context"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/repositories"
)

var ErrBadInput = errors.New("invalid input")

type Services struct {
	Master         Master
	Transactions   Transactions
	Access         Access
	Authentication Authentication
	Roles          Roles
	Users          Users
	Dashboard      Dashboard
	Authorization  Authorization
	Bootstrap      Bootstrap
}

func New(_ *config.Env, _ *laravel.App) Services {
	authorization := NewAuthorization(repositories.AuthorizationDB{})
	dashboard := NewDashboard(repositories.DashboardDB{}, authorization)
	return Services{
		Master:         NewMaster(repositories.MasterDB{}, dashboard, authorization),
		Transactions:   NewTransactions(repositories.TransactionsDB{}, dashboard),
		Access:         NewAccess(repositories.AccessDB{}, authorization),
		Authentication: NewAuthentication(repositories.AuthDB{}),
		Roles:          NewRoles(repositories.RolesDB{}),
		Users:          NewUsers(repositories.UsersDB{}, authorization),
		Dashboard:      dashboard,
		Authorization:  authorization,
		Bootstrap:      NewBootstrap(repositories.BootstrapDB{}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
