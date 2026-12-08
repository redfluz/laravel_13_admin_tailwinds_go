package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIsAdminToRolesTable(ctx context.Context) error {
	return schema.Alter(ctx, "roles", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
	})
}
