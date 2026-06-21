# inventory-app

Go 製の個人・小規模向け在庫管理 REST API。

## 技術スタック

| 役割 | 採用 |
|------|------|
| 言語 | Go |
| HTTPルーター | chi |
| DB | PostgreSQL 17 |
| DBドライバ | sqlx |
| マイグレーション | golang-migrate |
| バリデーション | go-playground/validator |
| 設定管理 | godotenv + os |
| コンテナ | Docker Compose |

## セットアップ

### 必要なツール

- Docker Desktop
- Go 1.25+

### 起動手順

```bash
# 1. DB を起動
make up

# 2. アプリを起動（マイグレーションも自動実行）
make run
```

アプリが `http://localhost:8080` で起動します。

### 停止

```bash
make down
```

## 開発コマンド

| コマンド | 説明 |
|---------|------|
| `make up` | PostgreSQL コンテナを起動 |
| `make down` | コンテナを停止・ボリューム削除 |
| `make run` | アプリをローカルで起動 |
| `make test` | テスト実行 |
| `make tidy` | go mod tidy |
| `make psql` | psql で DB に接続 |

## API エンドポイント

| Method | Path | 説明 |
|--------|------|------|
| GET | `/api/v1/items` | 商品一覧 |
| POST | `/api/v1/items` | 商品登録 |
| GET | `/api/v1/items/{id}` | 商品詳細 |
| PUT | `/api/v1/items/{id}` | 商品更新 |
| DELETE | `/api/v1/items/{id}` | 商品削除 |
| POST | `/api/v1/items/{id}/stock-in` | 入庫 |
| POST | `/api/v1/items/{id}/stock-out` | 出庫 |
| GET | `/api/v1/items/{id}/history` | 入出庫履歴 |

### リクエスト例

```bash
# 商品登録
curl -X POST http://localhost:8080/api/v1/items \
  -H "Content-Type: application/json" \
  -d '{"name":"Widget","sku":"WID-001","quantity":0,"location":"A1"}'

# 入庫
curl -X POST http://localhost:8080/api/v1/items/1/stock-in \
  -H "Content-Type: application/json" \
  -d '{"quantity":10,"note":"initial stock"}'

# 出庫
curl -X POST http://localhost:8080/api/v1/items/1/stock-out \
  -H "Content-Type: application/json" \
  -d '{"quantity":3,"note":"sold"}'
```

## 環境変数（.env）

```env
DATABASE_URL=postgres://myuser:mypassword@localhost:5432/inventory?sslmode=disable
PORT=8080
```

## DB 操作

```bash
# psql で接続
make psql

# よく使うコマンド
\dt          # テーブル一覧
\d items     # テーブル定義
\q           # 終了
```
