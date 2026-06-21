package testutil

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	pgmodule "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewPostgresContainer はPostgreSQL 17コンテナを起動し、マイグレーション済みの*gorm.DBと
// クリーンアップ関数を返す。TestMainで一度だけ呼び出すことを想定する。
func NewPostgresContainer(ctx context.Context) (*gorm.DB, func()) {
	pgContainer, err := pgmodule.Run(ctx,
		"postgres:17",
		pgmodule.WithDatabase("testdb"),
		pgmodule.WithUsername("testuser"),
		pgmodule.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2),
		),
	)
	if err != nil {
		panic("failed to start postgres container: " + err.Error())
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		panic("failed to get connection string: " + err.Error())
	}

	m, err := migrate.New("file://"+migrationsDir(), connStr)
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		panic("failed to create migrator: " + err.Error())
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		_ = pgContainer.Terminate(ctx)
		panic("failed to run migrations: " + err.Error())
	}
	sourceErr, dbErr := m.Close()
	_ = sourceErr
	_ = dbErr

	db, err := gorm.Open(postgres.New(postgres.Config{DSN: connStr}), &gorm.Config{})
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		panic("failed to connect to postgres: " + err.Error())
	}

	cleanup := func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		_ = pgContainer.Terminate(ctx)
	}
	return db, cleanup
}

// TruncateAll は各テストの開始前に全テーブルをリセットしてデータを分離する。
func TruncateAll(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.Exec(`TRUNCATE TABLE stock_transactions, items, users RESTART IDENTITY CASCADE`).Error; err != nil {
		t.Fatalf("TruncateAll: %v", err)
	}
}

// migrationsDir はgo.modを起点にdb/migrationsの絶対パスを返す。
func migrationsDir() string {
	_, currentFile, _, _ := runtime.Caller(0)
	dir := filepath.Dir(currentFile)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, "db", "migrations")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("go.mod not found")
		}
		dir = parent
	}
}
