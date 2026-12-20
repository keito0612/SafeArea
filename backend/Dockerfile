# =============================================================================
# Laravel for Go - Dockerfile
# =============================================================================

# -----------------------------------------------------------------------------
# 開発用ステージ（Debian ベース - ARM64対応）
# -----------------------------------------------------------------------------
FROM golang:1.27 AS development

WORKDIR /app

# 必要なツールをインストール
RUN apt-get update && apt-get install -y \
    git \
    curl \
    nodejs \
    npm \
    && rm -rf /var/lib/apt/lists/*

# Laravel CLI をインストール
RUN curl -fsSL https://laravel.com/install.sh | sh
ENV PATH="/root/.laravel/bin:${PATH}"

# Air（ホットリロード）をインストール
RUN go install github.com/air-verse/air@latest

# ポートを公開
EXPOSE 8000

# Air でホットリロード開発
CMD ["air", "-c", ".air.toml"]

# -----------------------------------------------------------------------------
# ビルド用ステージ
# -----------------------------------------------------------------------------
FROM golang:1.27 AS builder

WORKDIR /app

# 必要なツールをインストール
RUN apt-get update && apt-get install -y \
    git \
    nodejs \
    npm \
    && rm -rf /var/lib/apt/lists/*

# Go 依存関係をコピー
COPY go.mod go.sum ./
RUN go mod download

# Node 依存関係をコピー
COPY package.json package-lock.json ./
RUN npm ci

# ソースコードをコピー
COPY . .

# フロントエンドビルド
RUN npm run build

# Go バイナリビルド
RUN CGO_ENABLED=0 GOOS=linux go build -o app .

# -----------------------------------------------------------------------------
# 本番用ステージ
# -----------------------------------------------------------------------------
FROM debian:bookworm-slim AS production

WORKDIR /app

# 必要なランタイム依存関係
RUN apt-get update && apt-get install -y \
    ca-certificates \
    tzdata \
    && rm -rf /var/lib/apt/lists/*

# タイムゾーン設定
ENV TZ=Asia/Tokyo

# ビルド成果物をコピー
COPY --from=builder /app/app .
COPY --from=builder /app/public ./public
COPY --from=builder /app/resources/views ./resources/views
COPY --from=builder /app/storage ./storage

# ストレージディレクトリの権限設定
RUN mkdir -p storage/app/public storage/logs && \
    chmod -R 755 storage

# 非root ユーザーで実行
RUN useradd -m -u 1000 appuser && chown -R appuser:appuser /app
USER appuser

EXPOSE 8000

CMD ["./app"]
