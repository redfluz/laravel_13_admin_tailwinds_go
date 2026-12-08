package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleIDToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Nullable().Constrained().NullOnDelete()
	})
}
