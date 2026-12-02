package util

import (
	"regexp"
	"strings"
)

// 都道府県コードマップ
var prefectureCodeMap = map[string]string{
	"北海道":   "01",
	"青森県":   "02",
	"岩手県":   "03",
	"宮城県":   "04",
	"秋田県":   "05",
	"山形県":   "06",
	"福島県":   "07",
	"茨城県":   "08",
	"栃木県":   "09",
	"群馬県":   "10",
	"埼玉県":   "11",
	"千葉県":   "12",
	"東京都":   "13",
	"神奈川県": "14",
	"新潟県":   "15",
	"富山県":   "16",
	"石川県":   "17",
	"福井県":   "18",
	"山梨県":   "19",
	"長野県":   "20",
	"岐阜県":   "21",
	"静岡県":   "22",
	"愛知県":   "23",
	"三重県":   "24",
	"滋賀県":   "25",
	"京都府":   "26",
	"大阪府":   "27",
	"兵庫県":   "28",
	"奈良県":   "29",
	"和歌山県": "30",
	"鳥取県":   "31",
	"島根県":   "32",
	"岡山県":   "33",
	"広島県":   "34",
	"山口県":   "35",
	"徳島県":   "36",
	"香川県":   "37",
	"愛媛県":   "38",
	"高知県":   "39",
	"福岡県":   "40",
	"佐賀県":   "41",
	"長崎県":   "42",
	"熊本県":   "43",
	"大分県":   "44",
	"宮崎県":   "45",
	"鹿児島県": "46",
	"沖縄県":   "47",
}

// AddressInfo は住所から抽出した情報を表す
type AddressInfo struct {
	Prefecture     string // 都道府県名
	PrefectureCode string // 都道府県コード
	City           string // 市区町村名
}

// GetPrefectureCode は都道府県名から都道府県コードを取得する
func GetPrefectureCode(prefecture string) string {
	// 完全一致を試みる
	if code, ok := prefectureCodeMap[prefecture]; ok {
		return code
	}
	// 「県」「府」「都」がない場合も検索
	for pref, code := range prefectureCodeMap {
		if strings.HasPrefix(pref, prefecture) || strings.HasPrefix(prefecture, strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(pref, "県"), "府"), "都")) {
			return code
		}
	}
	return ""
}

// ParseAddress は住所文字列から都道府県と市区町村を抽出する
func ParseAddress(address string) *AddressInfo {
	info := &AddressInfo{}

	// 都道府県を抽出
	for pref, code := range prefectureCodeMap {
		if strings.HasPrefix(address, pref) {
			info.Prefecture = pref
			info.PrefectureCode = code
			address = strings.TrimPrefix(address, pref)
			break
		}
	}

	// 市区町村を抽出（市、区、町、村で終わる部分）
	cityPattern := regexp.MustCompile(`^(.+?[市区町村])`)
	if matches := cityPattern.FindStringSubmatch(address); len(matches) > 1 {
		info.City = matches[1]
	}

	return info
}
