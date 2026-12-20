.PHONY: up down logs shell build migrate fresh test help

# デフォルトターゲット
.DEFAULT_GOAL := help

# ===========================================================================
# Docker 操作
# ===========================================================================

up: ## 開発環境を起動
	docker-compose up -d

down: ## 開発環境を停止
	docker-compose down

logs: ## ログを表示
	docker-compose logs -f app

shell: ## アプリコンテナにシェル接続
	docker-compose exec app sh

db-shell: ## DBコンテナに接続
	docker-compose exec db psql -U postgres -d safearea

build: ## コンテナをビルド
	docker-compose build

rebuild: ## コンテナを再ビルド（キャッシュなし）
	docker-compose build --no-cache

# ===========================================================================
# Laravel コマンド
# ===========================================================================

migrate: ## マイグレーション実行
	docker-compose exec app laravel migrate

migrate-fresh: ## DBをリセットしてマイグレーション
	docker-compose exec app laravel migrate:fresh

migrate-status: ## マイグレーション状態を確認
	docker-compose exec app laravel migrate:status

routes: ## ルート一覧を表示
	docker-compose exec app laravel route:list

# ===========================================================================
# 開発コマンド
# ===========================================================================

test: ## テスト実行
	docker-compose exec app laravel test

lint: ## Lint実行
	docker-compose exec app go vet ./...

fmt: ## フォーマット
	docker-compose exec app gofmt -w .

# ===========================================================================
# 本番ビルド
# ===========================================================================

build-prod: ## 本番用イメージをビルド
	docker build --target production -t safearea-app:latest .

# ===========================================================================
# ヘルプ
# ===========================================================================

help: ## ヘルプを表示
	@echo "SafeArea Laravel for Go - Makefile Commands"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
