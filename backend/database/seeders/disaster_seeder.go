package seeders

import (
	"context"
	"fmt"

	laravelmodel "go.laravel.com/model"

	"app/database/factories"
	"app/internal/domain/model"
)

func seedDisasters(ctx context.Context) error {
	// 都道府県を取得してマップを作成
	prefMap, err := getPrefectureMap(ctx)
	if err != nil {
		return fmt.Errorf("failed to get prefectures: %w", err)
	}

	// 東日本大震災 - 江東区
	d1, err := factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeEarthquake
		d.Name = "東日本大震災"
		d.Year = 2011
		d.Damage = ptr("死者・行方不明者約2万2000人、建物全壊約12万棟")
		d.PrefectureID = prefMap["13"]
		d.CityName = ptr("江東区")
	})
	if err != nil {
		return err
	}

	// 東日本大震災 - 浦安市
	_, err = factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeEarthquake
		d.Name = "東日本大震災"
		d.Year = 2011
		d.Damage = ptr("液状化による道路陥没、断水被害")
		d.PrefectureID = prefMap["12"]
		d.CityName = ptr("浦安市")
	})
	if err != nil {
		return err
	}

	// 令和元年台風19号 - 世田谷区
	d3, err := factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeTyphoon
		d.Name = "令和元年東日本台風（台風19号）"
		d.Year = 2019
		d.Damage = ptr("河川氾濫、浸水被害多数")
		d.PrefectureID = prefMap["13"]
		d.CityName = ptr("世田谷区")
	})
	if err != nil {
		return err
	}

	// 令和元年台風19号 - 大田区
	_, err = factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeFlood
		d.Name = "令和元年東日本台風（台風19号）"
		d.Year = 2019
		d.Damage = ptr("多摩川氾濫による浸水")
		d.PrefectureID = prefMap["13"]
		d.CityName = ptr("大田区")
	})
	if err != nil {
		return err
	}

	// 阪神・淡路大震災
	_, err = factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeEarthquake
		d.Name = "阪神・淡路大震災"
		d.Year = 1995
		d.Damage = ptr("死者6,434人、全壊約10万棟")
		d.PrefectureID = prefMap["28"]
		d.CityName = ptr("神戸市")
	})
	if err != nil {
		return err
	}

	// 熊本地震
	_, err = factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeEarthquake
		d.Name = "熊本地震"
		d.Year = 2016
		d.Damage = ptr("死者273人、全壊約8,700棟")
		d.PrefectureID = prefMap["43"]
		d.CityName = ptr("熊本市")
	})
	if err != nil {
		return err
	}

	// 西日本豪雨
	_, err = factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeFlood
		d.Name = "平成30年7月豪雨（西日本豪雨）"
		d.Year = 2018
		d.Damage = ptr("死者・行方不明者245人、土砂災害多発")
		d.PrefectureID = prefMap["34"]
		d.CityName = ptr("広島市")
	})
	if err != nil {
		return err
	}

	// 令和2年7月豪雨
	_, err = factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeFlood
		d.Name = "令和2年7月豪雨"
		d.Year = 2020
		d.Damage = ptr("球磨川氾濫、死者67人")
		d.PrefectureID = prefMap["43"]
		d.CityName = ptr("人吉市")
	})
	if err != nil {
		return err
	}

	// 渋谷区の災害（テスト用）
	d9, err := factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeFlood
		d.Name = "平成12年東海豪雨"
		d.Year = 2000
		d.Damage = ptr("地下街浸水、交通マヒ")
		d.PrefectureID = prefMap["13"]
		d.CityName = ptr("渋谷区")
	})
	if err != nil {
		return err
	}

	d10, err := factories.Disaster.Create(ctx, func(d *model.Disaster) {
		d.Type = model.DisasterTypeEarthquake
		d.Name = "東日本大震災"
		d.Year = 2011
		d.Damage = ptr("帰宅困難者多数発生、エレベーター閉じ込め")
		d.PrefectureID = prefMap["13"]
		d.CityName = ptr("渋谷区")
	})
	if err != nil {
		return err
	}

	// 災害エリアデータ
	// 東日本大震災 - 江東区
	_, err = factories.DisasterArea.Create(ctx, func(da *model.DisasterArea) {
		da.DisasterID = d1.ID
		da.PrefectureID = prefMap["13"]
		da.CityName = "江東区豊洲"
		da.DamageSummary = ptr("液状化による地盤沈下、マンホール浮上")
	})
	if err != nil {
		return err
	}

	_, err = factories.DisasterArea.Create(ctx, func(da *model.DisasterArea) {
		da.DisasterID = d1.ID
		da.PrefectureID = prefMap["13"]
		da.CityName = "江東区有明"
		da.DamageSummary = ptr("液状化被害、道路損壊")
	})
	if err != nil {
		return err
	}

	// 令和元年台風19号 - 世田谷区
	_, err = factories.DisasterArea.Create(ctx, func(da *model.DisasterArea) {
		da.DisasterID = d3.ID
		da.PrefectureID = prefMap["13"]
		da.CityName = "世田谷区玉川"
		da.DamageSummary = ptr("多摩川氾濫による床上浸水")
	})
	if err != nil {
		return err
	}

	_, err = factories.DisasterArea.Create(ctx, func(da *model.DisasterArea) {
		da.DisasterID = d3.ID
		da.PrefectureID = prefMap["13"]
		da.CityName = "世田谷区野毛"
		da.DamageSummary = ptr("浸水被害、避難勧告発令")
	})
	if err != nil {
		return err
	}

	// 渋谷区
	_, err = factories.DisasterArea.Create(ctx, func(da *model.DisasterArea) {
		da.DisasterID = d9.ID
		da.PrefectureID = prefMap["13"]
		da.CityName = "渋谷区渋谷"
		da.DamageSummary = ptr("地下街への浸水")
	})
	if err != nil {
		return err
	}

	_, err = factories.DisasterArea.Create(ctx, func(da *model.DisasterArea) {
		da.DisasterID = d10.ID
		da.PrefectureID = prefMap["13"]
		da.CityName = "渋谷区道玄坂"
		da.DamageSummary = ptr("ビル内エレベーター停止")
	})
	if err != nil {
		return err
	}

	return nil
}

// getPrefectureMap returns a map of prefecture code to prefecture ID
func getPrefectureMap(ctx context.Context) (map[string]*int64, error) {
	prefectures, err := laravelmodel.Query[model.Prefecture]().Get(ctx)
	if err != nil {
		return nil, err
	}

	prefMap := make(map[string]*int64)
	for _, pref := range prefectures {
		id := pref.ID
		prefMap[pref.Code] = &id
	}

	return prefMap, nil
}

func ptr(s string) *string {
	return &s
}
