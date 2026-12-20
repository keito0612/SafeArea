package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPrefecturesTable(ctx context.Context) error {
	return schema.Create(ctx, "prefectures", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()     // 01-47
		table.String("name")              // 都道府県名
		table.String("name_kana")         // ふりがな
		table.String("region").Nullable() // 地方名（関東、関西など）
		table.Timestamps()
	})
}
