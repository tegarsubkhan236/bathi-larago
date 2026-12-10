package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"
)

func prefixTable(oldName, newName string) func(context.Context) error {
	return func(ctx context.Context) error {
		oldExists, err := schema.HasTable(ctx, oldName)
		if err != nil {
			return err
		}
		newExists, err := schema.HasTable(ctx, newName)
		if err != nil {
			return err
		}
		if oldExists && newExists {
			return fmt.Errorf("both %s and %s exist", oldName, newName)
		}
		if !oldExists {
			if newExists {
				return nil
			}
			return fmt.Errorf("neither %s nor %s exists", oldName, newName)
		}
		return schema.Rename(ctx, oldName, newName)
	}
}
