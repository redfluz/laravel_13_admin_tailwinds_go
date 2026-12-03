package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolesAndPagesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Unique("user_id", "role_id")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("route_path").Unique()
		table.String("icon").Default("layout-list")
		table.Integer("order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "page_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("page_id").Constrained().CascadeOnDelete()
		table.Boolean("can_read").Default(false)
		table.Boolean("can_add").Default(false)
		table.Boolean("can_update").Default(false)
		table.Boolean("can_remove").Default(false)
		table.Unique("role_id", "page_id")
		table.Timestamps()
	})
}
