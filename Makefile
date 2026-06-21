.PHONY: up down run build test test-unit test-integration tidy psql

# コンテナ（app + db）をビルドして起動
up:
	docker compose up --build -d

# コンテナを停止・削除
down:
	docker compose down -v

# アプリをローカルで起動（DB は up で起動済みであること）
run:
	go run ./cmd/main.go

# ローカルでビルドのみ
build:
	go build -o ./tmp/server ./cmd/main.go

# ユニットテスト（外部依存なし・高速）
test-unit:
	go test ./... -v -count=1 -race

# 統合テスト（Dockerデーモン必要）
test-integration:
	go test ./... -v -count=1 -race -tags integration -timeout 120s

# 全テスト（ユニット + 統合）
test: test-unit test-integration

# 依存関係を整理
tidy:
	go mod tidy

# DB 接続（psql）
psql:
	docker compose exec db psql -U myuser -d inventory
