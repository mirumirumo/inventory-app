# 在庫管理アプリ仕様

## プロジェクト概要

Go製の個人・小規模向け在庫管理REST API。PostgreSQLをデータストアとし、シンプルな3層アーキテクチャで構成する。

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

## アーキテクチャ

3層アーキテクチャ（handler → service → repository）。

```
handler     # HTTPリクエスト/レスポンス処理
  ↓
service     # ビジネスロジック
  ↓
repository  # DB操作
```

依存は常に上から下の方向のみ。serviceはrepositoryのinterfaceに依存し、具体実装には依存しない。

## ディレクトリ構成

```
inventory-app/
├── cmd/
│   └── main.go
├── internal/
│   ├── handler/
│   │   └── item.go
│   ├── service/
│   │   └── item.go
│   ├── repository/
│   │   └── item.go
│   └── model/
│       └── item.go
├── db/
│   └── migrations/
├── config/
│   └── config.go
├── docker-compose.yml
├── .env
├── go.mod
└── go.sum
```

## ドメインモデル

### Item（商品）

```go
type Item struct {
    ID        int       `db:"id"         json:"id"`
    Name      string    `db:"name"       json:"name"       validate:"required"`
    SKU       string    `db:"sku"        json:"sku"        validate:"required"`
    Quantity  int       `db:"quantity"   json:"quantity"`
    Location  string    `db:"location"   json:"location"`
    CreatedAt time.Time `db:"created_at" json:"created_at"`
    UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
```

### StockTransaction（入出庫履歴）

```go
type TransactionType string

const (
    TransactionIn  TransactionType = "IN"
    TransactionOut TransactionType = "OUT"
)

type StockTransaction struct {
    ID        int             `db:"id"         json:"id"`
    ItemID    int             `db:"item_id"    json:"item_id"`
    Type      TransactionType `db:"type"       json:"type"`
    Quantity  int             `db:"quantity"   json:"quantity"`
    Note      string          `db:"note"       json:"note"`
    CreatedAt time.Time       `db:"created_at" json:"created_at"`
}
```

## APIエンドポイント

```
GET    /api/v1/items                  # 商品一覧（検索・ページネーション）
POST   /api/v1/items                  # 商品登録
GET    /api/v1/items/{id}             # 商品詳細
PUT    /api/v1/items/{id}             # 商品更新
DELETE /api/v1/items/{id}             # 商品削除

POST   /api/v1/items/{id}/stock-in    # 入庫
POST   /api/v1/items/{id}/stock-out   # 出庫
GET    /api/v1/items/{id}/history     # 入出庫履歴
```

## インフラ構成（Docker Compose）

```yaml
services:
  db:
    image: postgres:17
    container_name: postgres_container
    environment:
      POSTGRES_USER: myuser
      POSTGRES_PASSWORD: mypassword
      POSTGRES_DB: inventory
    ports:
      - "5432:5432"
    volumes:
      - db_data:/var/lib/postgresql/data
    restart: unless-stopped
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U myuser -d inventory"]
      interval: 10s
      timeout: 5s
      retries: 5

volumes:
  db_data:
```

## 環境変数（.env）

```env
DATABASE_URL=postgres://myuser:mypassword@localhost:5432/inventory?sslmode=disable
PORT=8080
```

## main.go の骨格

```go
func main() {
    godotenv.Load()

    db, _ := sqlx.Connect("postgres", os.Getenv("DATABASE_URL"))

    repo    := repository.NewItemRepository(db)
    svc     := service.NewItemService(repo)
    handler := handler.NewItemHandler(svc)

    r := chi.NewRouter()
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)

    r.Route("/api/v1", func(r chi.Router) {
        r.Get("/items", handler.List)
        r.Post("/items", handler.Create)
        r.Get("/items/{id}", handler.Get)
        r.Put("/items/{id}", handler.Update)
        r.Delete("/items/{id}", handler.Delete)
        r.Post("/items/{id}/stock-in", handler.StockIn)
        r.Post("/items/{id}/stock-out", handler.StockOut)
        r.Get("/items/{id}/history", handler.History)
    })

    http.ListenAndServe(":"+os.Getenv("PORT"), r)
}
```

## 実装順序

1. Docker Compose でPostgreSQL起動
2. マイグレーションファイルでテーブル作成
3. `repository` 層の実装
4. `service` 層の実装
5. `handler` 層の実装
6. `curl` または Bruno/Postman で動作確認

## DB接続・操作

```bash
# psqlで接続
docker compose exec db psql -U myuser -d inventory

# よく使うpsqlコマンド
\dt          # テーブル一覧
\d items     # テーブル定義
\q           # 終了
```