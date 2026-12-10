package rules

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/services"
)

var UniqueEmail = rule.Func(func(ctx context.Context, field validation.Field) error {
	exists, err := services.From(ctx).Access.EmailExists(ctx, field.String())
	if err != nil {
		return err
	}
	if exists {
		return field.Fail("The :attribute has already been taken.")
	}
	return nil
})
