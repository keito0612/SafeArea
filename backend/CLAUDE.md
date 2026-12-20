@AGENTS.md

# SafeArea API - Laravel for Go

## 概要

SafeAreaは災害リスク可視化APIサービスです。住所から災害リスク情報と過去の災害履歴を取得できます。

## アーキテクチャ

レイヤードアーキテクチャ + MVC パターンを採用しています。

```
Controller → UseCase → Repository → DB (災害履歴)
                ↓
            RiskDataProvider → ローカルファイル/S3 (リスクデータJSON)
                ↓
            GeocodingClient → 国土地理院API
```

## APIエンドポイント

| Method | Path | 説明 |
|--------|------|------|
| GET | `/api/health` | ヘルスチェック |
| GET | `/api/search?address=xxx` | 災害リスク検索 |
| GET | `/api/search/disasters?address=xxx` | 過去の災害履歴 |

## プロジェクト構成

```
internal/
├── controller/              # コントローラー層（HTTP処理）
│   ├── health_controller.go
│   ├── search_controller.go
│   └── disaster_controller.go
├── usecase/                 # ユースケース層（ビジネスロジック）
│   ├── search_usecase.go        # インターフェース
│   ├── search_usecase_impl.go   # 実装
│   ├── disaster_usecase.go
│   └── disaster_usecase_impl.go
├── domain/                  # ドメイン層
│   ├── model/               # エンティティ
│   │   ├── disaster.go
│   │   ├── disaster_area.go
│   │   └── risk.go          # MeshRiskData等
│   └── repository/          # リポジトリインターフェース
│       ├── disaster_repository.go
│       ├── risk_data_provider.go
│       └── geocoding_client.go
├── infrastructure/          # インフラストラクチャ層
│   ├── persistence/         # DB関連リポジトリ実装
│   │   └── disaster_repository.go
│   └── external/            # 外部リソースアクセス
│       ├── geocoding_client.go
│       ├── risk_data_provider.go
│       ├── jshis_client.go      # J-SHIS APIクライアント
│       └── hazardmap_client.go  # ハザードマップタイルクライアント
├── batch/                   # バッチ処理
│   ├── job.go               # BatchJobインターフェース
│   ├── orchestrator.go      # バッチオーケストレーター
│   ├── jshis_importer.go    # J-SHISインポーター
│   ├── hazardmap_importer.go # ハザードマップインポーター
│   ├── tile_analyzer.go     # タイル画像解析
│   └── risk_data_merger.go  # リスクデータマージャー
├── dto/                     # DTO
│   ├── request/
│   │   └── search.go
│   ├── response/
│   │   ├── search.go
│   │   ├── disaster.go
│   │   └── error.go
│   └── external/
│       └── jshis_response.go # J-SHIS APIレスポンス
└── util/                    # ユーティリティ
    └── mesh.go              # メッシュコード変換

cmd/
└── batch/
    └── orchestrator/
        └── main.go          # バッチオーケストレーターエントリーポイント

services/
└── services.go              # DIコンテナ（全レイヤーのワイヤリング）

routes/
└── api.go                   # APIルート定義

data/
└── risk_data.json           # リスクデータ（ローカル開発用）
```

## 環境変数

### API

| 変数名 | 説明 | デフォルト |
|--------|------|-----------|
| `RISK_DATA_SOURCE` | リスクデータソース (local/s3) | `local` |
| `RISK_DATA_LOCAL_PATH` | ローカルファイルパス | `data/risk_data.json` |
| `RISK_DATA_S3_BUCKET` | S3バケット名 | - |
| `RISK_DATA_S3_KEY` | S3オブジェクトキー | - |

### バッチ処理

| 変数名 | 説明 | デフォルト |
|--------|------|-----------|
| `ENV` | 環境 (local/production) | `local` |
| `BATCH_CONTINUE_ON_ERROR` | 失敗時に継続するか | `true` |
| `BATCH_TIMEOUT_MINUTES` | タイムアウト（分） | `60` |
| `BATCH_INTERVAL_MINUTES` | カスタム実行間隔（分） | - |
| `JSHIS_RATE_LIMIT` | J-SHIS APIレートリミット（req/sec） | `1` |
| `JSHIS_PREFECTURES` | 対象都道府県コード（カンマ区切り） | 全都道府県 |
| `HAZARDMAP_RATE_LIMIT` | ハザードマップAPIレートリミット（req/sec） | `5` |
| `HAZARDMAP_MESHCODES` | 対象メッシュコード（カンマ区切り） | - |

## バッチ処理

リスクデータを外部APIから取得・更新するバッチ処理システム。

### スケジュール

| 環境 | 実行間隔 |
|------|----------|
| ローカル (`ENV=local`) | 10分ごと |
| 本番 (`ENV=production`) | 1ヶ月ごと |

※ `BATCH_INTERVAL_MINUTES` でカスタム間隔を指定可能

### 実行方法

```bash
# 単発実行（全ジョブ）
go run cmd/batch/orchestrator/main.go

# スケジューラーモード（定期実行）
go run cmd/batch/orchestrator/main.go --scheduler

# ローカル環境でスケジューラー起動（10分間隔）
ENV=local go run cmd/batch/orchestrator/main.go --scheduler

# 本番環境でスケジューラー起動（1ヶ月間隔）
ENV=production go run cmd/batch/orchestrator/main.go --scheduler

# dry-runモード
go run cmd/batch/orchestrator/main.go --dry-run

# 特定ジョブのみ実行
go run cmd/batch/orchestrator/main.go --job=jshis_importer

# 並列実行
go run cmd/batch/orchestrator/main.go --parallel

# ジョブ一覧表示
go run cmd/batch/orchestrator/main.go --list

# カスタム間隔でスケジューラー起動（5分間隔）
BATCH_INTERVAL_MINUTES=5 go run cmd/batch/orchestrator/main.go --scheduler
```

### ジョブ一覧

| ジョブ名 | 説明 |
|---------|------|
| `jshis_importer` | J-SHISから地震・液状化データを取得 |
| `hazardmap_importer` | ハザードマップポータルから洪水・津波・土砂データを取得 |
| `risk_data_merger` | 各ソースのリスクデータをマージ |

## 開発コマンド

```bash
# Docker環境起動
docker-compose up -d

# マイグレーション
docker-compose exec app laravel migrate

# 開発サーバー（Airによるホットリロード）
docker-compose up

# テスト
go test ./...
```

## コーディング規約

### 命名規則

| 対象 | 規則 | 例 |
|------|------|-----|
| ファイル名 | snake_case | `risk_usecase.go` |
| 構造体 | PascalCase | `SearchUseCase` |
| インターフェース | PascalCase | `DisasterRepository` |
| メソッド | PascalCase | `GetDisasterHistory` |
| 変数 | camelCase | `riskLevel` |

### レイヤー間の依存関係

- Controller → UseCase → Repository/Provider
- 上位レイヤーは下位レイヤーのインターフェースに依存
- 実装はDIコンテナ（services.go）で注入
