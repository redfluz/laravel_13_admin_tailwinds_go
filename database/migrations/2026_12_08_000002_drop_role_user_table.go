package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func dropRoleUserTable(ctx context.Context) error {
	has, err := schema.HasTable(ctx, "role_user")
	if err != nil {
		return err
	}
	if !has {
		return nil
	}

	if _, err := db.Exec(ctx, `
		UPDATE users
		SET role_id = (
			SELECT role_id FROM role_user
			WHERE role_user.user_id = users.id
			LIMIT 1
		)
		WHERE role_id IS NULL
			AND EXISTS (SELECT 1 FROM role_user WHERE role_user.user_id = users.id)
	`); err != nil {
		return err
	}

	return schema.Drop(ctx, "role_user")
}
