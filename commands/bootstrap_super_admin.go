package commands

import (
	"context"
	"errors"

	"go.laravel.com/console"

	"app/services"
)

type BootstrapSuperAdmin struct{}

func (*BootstrapSuperAdmin) Name() string        { return "auth:bootstrap-super-admin" }
func (*BootstrapSuperAdmin) Description() string { return "Create the first super admin account" }

func (*BootstrapSuperAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "Name", console.Required())
	if err != nil {
		return err
	}
	email, err := c.Ask(ctx, "Email", console.Required())
	if err != nil {
		return err
	}
	if err := services.From(ctx).Bootstrap.CreateSuperAdmin(ctx, name, email); errors.Is(err, services.ErrInvalid) {
		return errors.New("enter a valid email")
	} else if err != nil {
		return err
	}
	c.Success("Super admin created. Sign in with an email OTP.")
	return nil
}
