package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivityLogTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_log", func(table *schema.Blueprint) {
		table.ID()
		table.String("log_name").Nullable().Index()
		table.String("description")
		table.String("subject_type").Nullable()
		table.String("subject_id").Nullable()
		table.String("causer_type").Nullable()
		table.String("causer_id").Nullable()
		table.String("event").Nullable()
		table.JSON("attribute_changes").Nullable()
		table.JSON("properties").Nullable()
		table.Timestamps()

		table.Index("subject_type", "subject_id")
		table.Index("causer_type", "causer_id")
	})
}
