package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDisastersTable(ctx context.Context) error {
	return schema.Create(ctx, "disasters", func(table *schema.Blueprint) {
		table.ID()
		table.String("type").Index()
		table.String("name")
		table.Integer("year").Index()
		table.Text("damage").Nullable()
		table.ForeignID("prefecture_id").Nullable().Constrained().NullOnDelete()
		table.String("city_name").Nullable()
		table.Timestamps()
	})
}
