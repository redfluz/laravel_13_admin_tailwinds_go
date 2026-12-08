package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessagesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sender_id").References("users").CascadeOnDelete()
		table.ForeignID("receiver_id").References("users").CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("messages").NullOnDelete()
		table.Text("message").Nullable()
		table.String("attachment").Nullable()
		table.String("attachment_type").Nullable()
		table.String("original_name").Nullable()
		table.Boolean("is_read").Default(false)
		table.SoftDeletes()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "message_deletions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("message_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Unique("message_id", "user_id")
		table.Timestamps()
	})
}
