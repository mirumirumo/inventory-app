package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/redis/go-redis/v9"
	"github.com/user/inventory-app/config"
	"github.com/user/inventory-app/internal/handler"
	"github.com/user/inventory-app/internal/middleware"
	"github.com/user/inventory-app/internal/repository"
	"github.com/user/inventory-app/internal/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file found: %v", err)
	}

	cfg := config.Load()

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET must be set")
	}
	if cfg.RedisAddr == "" {
		log.Fatal("REDIS_ADDR must be set")
	}

	if err := runMigrations(cfg.DatabaseURL); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	db, err := gorm.Open(postgres.New(postgres.Config{DSN: cfg.DatabaseURL}), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to access underlying sql.DB: %v", err)
	}
	defer sqlDB.Close()

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	itemRepo := repository.NewItemRepository(db)
	itemSvc := service.NewItemService(itemRepo)
	itemH := handler.NewItemHandler(itemSvc)

	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(rdb)
	authSvc := service.NewAuthService(userRepo, sessionRepo, cfg.JWTSecret)
	authH := handler.NewAuthHandler(authSvc)

	e := echo.New()
	e.HideBanner = true
	e.Validator = handler.NewValidator()
	e.Use(echomw.Logger())
	e.Use(echomw.Recover())

	api := e.Group("/api/v1")

	// 公開ルート（認証不要）
	api.POST("/auth/register", authH.Register)
	api.POST("/auth/login", authH.Login)

	// 保護ルート（JWT + Redis セッション確認）
	protected := api.Group("")
	protected.Use(middleware.Authenticate(cfg.JWTSecret, sessionRepo))
	protected.POST("/auth/logout", authH.Logout)
	protected.GET("/items", itemH.List)
	protected.POST("/items", itemH.Create)
	protected.GET("/items/:id", itemH.Get)
	protected.PUT("/items/:id", itemH.Update)
	protected.DELETE("/items/:id", itemH.Delete)
	protected.POST("/items/:id/stock-in", itemH.StockIn)
	protected.POST("/items/:id/stock-out", itemH.StockOut)
	protected.GET("/items/:id/history", itemH.History)

	log.Printf("server listening on :%s", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}

// runMigrations はアプリ起動時にマイグレーションを自動実行する
func runMigrations(databaseURL string) error {
	m, err := migrate.New("file://db/migrations", databaseURL)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
