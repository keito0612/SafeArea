# SafeArea Backend - Claude Code 指示書

## プロジェクト概要

| 項目 | 内容 |
|------|------|
| アプリ名 | SafeArea Backend |
| 概要 | 災害リスク可視化APIサービス |
| 言語 | Go 1.23 |
| ランタイム | AWS Lambda |

## 技術スタック

| 項目 | 技術 |
|------|------|
| ルーター | chi |
| ORM | GORM |
| DB | PostgreSQL |
| バリデーション | go-playground/validator |
| ログ | log/slog (標準) |

## アーキテクチャ

レイヤードアーキテクチャを採用

```
Controller → UseCase → Repository → DB (災害履歴)
                ↓
            RiskDataProvider → S3/ローカルファイル (リスクデータJSON)
                ↓
            GeocodingClient → 国土地理院API
```

※ Repository = DB操作、Provider/Client = 外部リソースアクセス として役割を分離

### フォルダ構成

```
cmd/
├── api/                  # Lambda API エントリーポイント
├── batch/                # バッチ処理
└── tools/                # データ変換ツール
    └── convert_risk_data/ # リスクデータ変換CLI

data/                     # リスクデータJSON（gitignore対象）

internal/
├── controller/           # コントローラー層（HTTP処理）
├── usecase/              # ユースケース層（ビジネスロジック）
│   ├── xxx_usecase.go    # インターフェース
│   └── xxx_usecase_impl.go # 実装
├── domain/               # ドメイン層
│   ├── model/            # エンティティ（MeshRiskData等）
│   └── repository/       # リポジトリインターフェース
├── infrastructure/       # インフラストラクチャ層
│   ├── persistence/      # DB関連リポジトリ実装
│   └── external/         # 外部リソースアクセス（API、S3、ファイル等）
├── util/                 # ユーティリティ（メッシュコード変換等）
└── dto/                  # DTO
    ├── request/
    └── response/
```

## コーディング規約

### 命名規則

| 対象 | 規則 | 例 |
|------|------|-----|
| ファイル名 | snake_case | `risk_usecase.go` |
| 構造体 | PascalCase | `RiskUseCase` |
| インターフェース | PascalCase | `RiskRepository` |
| メソッド | PascalCase | `GetRisk` |
| 変数 | camelCase | `riskLevel` |

### インターフェース

- UseCaseとRepositoryは必ずインターフェースを定義
- テスト時にモック化できるようにする

```go
// Good
type RiskUseCase interface {
    GetRisk(ctx context.Context, address string) (*response.RiskResponse, error)
}

type riskUseCaseImpl struct {
    repo repository.RiskRepository
}

// Bad - インターフェースなし
type RiskUseCase struct {
    repo *RiskRepositoryImpl
}
```

### エラーハンドリング

```go
// Good - エラーをラップ
if err != nil {
    return nil, fmt.Errorf("failed to get risk: %w", err)
}

// Bad - エラー無視
risk, _ := repo.Find(ctx, id)
```

### コンテキスト

- 全てのメソッドの第一引数は `context.Context`

```go
// Good
func (u *riskUseCaseImpl) GetRisk(ctx context.Context, address string) (*RiskResponse, error)

// Bad
func (u *riskUseCaseImpl) GetRisk(address string) (*RiskResponse, error)
```

## エラーレスポンス形式

### 通常エラー

```json
{
  "success": false,
  "error": {
    "code": "ADDRESS_NOT_FOUND",
    "message": "住所が見つかりませんでした"
  }
}
```

### バリデーションエラー

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "入力内容に問題があります",
    "details": [
      { "field": "address", "message": "必須項目です" }
    ]
  }
}
```

### エラーコード一覧

| コード | HTTP | 意味 |
|--------|------|------|
| `VALIDATION_ERROR` | 400 | 入力値エラー |
| `ADDRESS_NOT_FOUND` | 404 | 住所から座標取得失敗 |
| `RISK_DATA_NOT_FOUND` | 404 | リスクデータなし |
| `EXTERNAL_API_ERROR` | 502 | 外部API失敗 |
| `DATABASE_ERROR` | 500 | DB失敗 |
| `INTERNAL_ERROR` | 500 | その他 |

## 外部API

| API | 用途 | タイムアウト | リトライ |
|-----|------|-------------|----------|
| 国土地理院 | ジオコーディング | 5秒 | 1回 |
| ハザードマップポータル | 災害データ | 10秒 | 1回 |
| J-SHIS | 地震・液状化 | 5秒 | 1回 |

## テスト

### テスト方針

- AAAパターン（Arrange-Act-Assert）
- モックはインターフェースで実装
- テストファイルは同じフォルダに配置

```go
func TestRiskUseCase_GetRisk(t *testing.T) {
    // Arrange
    mockRepo := &MockRiskRepository{}
    usecase := NewRiskUseCase(mockRepo)

    // Act
    result, err := usecase.GetRisk(ctx, "東京都渋谷区")

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, "medium", result.OverallRisk)
}
```

### テスト実行

```bash
go test ./...
go test -cover ./...
go test -v ./...
```

## 開発コマンド

```bash
# ローカル実行
go run cmd/api/main.go

# DB起動
docker-compose up -d

# Lint
golangci-lint run

# ビルド（Lambda用）
GOOS=linux GOARCH=amd64 go build -o bootstrap cmd/api/main.go

# 災害データのインポート
go run scripts/import-disasters/main.go

# シード実行（災害データをDBに投入）
make seed-disasters
```

## 災害履歴データ

### データソース
- 内閣府・気象庁の公開データ（CSV/Excel）

### 取得・登録フロー
1. CSVダウンロード（内閣府・気象庁サイトから）
2. データ加工（`scripts/import-disasters/`）
3. DBに保存（シードスクリプト）

### 対象期間
- 過去50年（1975年〜現在）

詳細は [README.md](./README.md) を参照

## リスクデータ

### 対象リスク
| リスク種別 | データソース | 判定基準 |
|-----------|-------------|----------|
| 地震 (earthquake) | J-SHIS | 30年確率 > 26%: high, > 6%: medium |
| 液状化 (liquefaction) | J-SHIS | PL値 > 15: high, > 5: medium |
| 洪水 (flood) | ハザードマップポータル | 浸水深 > 3m: high, > 0.5m: medium |
| 土砂災害 (landslide) | ハザードマップポータル | 特別警戒区域: high, 警戒区域: medium |
| 津波 (tsunami) | ハザードマップポータル | 浸水深 > 2m: high, > 0.3m: medium |

### データフロー
1. 外部APIからリスクデータを取得（バッチ処理）
2. `convert_risk_data` ツールでJSON形式に変換
3. S3（本番）/ data/フォルダ（ローカル）に保存
4. Lambda起動時にメモリにロード（キャッシュ）
5. 緯度経度 → メッシュコード変換 → リスクデータ検索

### データ変換コマンド
```bash
# サンプルデータ生成
go run cmd/tools/convert_risk_data/main.go sample --output=data/risk_data.json

# J-SHISデータ変換
go run cmd/tools/convert_risk_data/main.go jshis --input=jshis.csv --output=data/earthquake.json --type=earthquake

# 複数ファイルをマージ
go run cmd/tools/convert_risk_data/main.go merge --earthquake=data/earthquake.json --output=data/risk_data.json
```

## DB接続

- グローバル変数でコネクション再利用
- Lambda同時実行数: 10〜20に制限
- タイムアウト: 接続5秒、クエリ10秒

## 環境変数

| 変数名 | 説明 | デフォルト |
|--------|------|-----------|
| `ENV` | 環境 (local/dev/prod) | - |
| `DB_HOST` | DBホスト | - |
| `DB_PORT` | DBポート | - |
| `DB_NAME` | DB名 | - |
| `DB_USER` | DBユーザー | - |
| `DB_PASSWORD` | DBパスワード | - |
| `GEOCODING_API_URL` | 国土地理院API URL | - |
| `RISK_DATA_SOURCE` | リスクデータソース (local/s3) | `local` |
| `RISK_DATA_LOCAL_PATH` | ローカルファイルパス | `data/risk_data.json` |
| `RISK_DATA_S3_BUCKET` | S3バケット名 | - |
| `RISK_DATA_S3_KEY` | S3オブジェクトキー | `risk_data.json` |

## 参考ドキュメント

- [ARCHITECTURE.md](./ARCHITECTURE.md) - アーキテクチャ詳細
- [README.md](./README.md) - セットアップ手順
