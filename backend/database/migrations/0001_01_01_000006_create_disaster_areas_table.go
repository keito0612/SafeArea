package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDisasterAreasTable(ctx context.Context) error {
	return schema.Create(ctx, "disaster_areas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("disaster_id").Constrained().CascadeOnDelete()
		table.ForeignID("prefecture_id").Nullable().Constrained().NullOnDelete()
		table.String("city_name").Index()
		table.Text("damage_summary").Nullable()
		table.Timestamps()
	})
}
