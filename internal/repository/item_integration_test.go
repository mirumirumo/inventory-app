//go:build integration

package repository_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/inventory-app/internal/model"
	"github.com/user/inventory-app/internal/repository"
	"github.com/user/inventory-app/internal/testutil"
	"gorm.io/gorm"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	ctx := context.Background()
	db, cleanup := testutil.NewPostgresContainer(ctx)
	testDB = db
	code := m.Run()
	cleanup()
	os.Exit(code)
}

// newItem はテスト用の Item を作成してDBに挿入し、IDを返す。
func newItem(t *testing.T, repo repository.ItemRepository, name, sku string, qty int) *model.Item {
	t.Helper()
	item := &model.Item{Name: name, SKU: sku, Quantity: qty, Location: "Shelf A"}
	require.NoError(t, repo.Create(context.Background(), item))
	return item
}

func TestItemRepository_Create_And_GetByID(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Widget", "W-001", 10)
	assert.NotZero(t, item.ID)
	assert.False(t, item.CreatedAt.IsZero())

	got, err := repo.GetByID(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Equal(t, item.Name, got.Name)
	assert.Equal(t, item.SKU, got.SKU)
	assert.Equal(t, item.Quantity, got.Quantity)
}

func TestItemRepository_List_Empty(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	items, err := repo.List(context.Background())
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestItemRepository_List_Multiple(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	newItem(t, repo, "Item A", "A-001", 1)
	newItem(t, repo, "Item B", "B-001", 2)
	newItem(t, repo, "Item C", "C-001", 3)

	items, err := repo.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, items, 3)
	// ID昇順に並んでいること
	assert.Less(t, items[0].ID, items[1].ID)
	assert.Less(t, items[1].ID, items[2].ID)
}

func TestItemRepository_GetByID_NotFound(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	_, err := repo.GetByID(context.Background(), 99999)
	assert.True(t, errors.Is(err, model.ErrNotFound))
}

func TestItemRepository_Update_OK(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Original", "O-001", 5)
	item.Name = "Updated"
	item.SKU = "U-001"
	item.Location = "Shelf B"

	require.NoError(t, repo.Update(context.Background(), item))

	got, err := repo.GetByID(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated", got.Name)
	assert.Equal(t, "U-001", got.SKU)
	assert.Equal(t, "Shelf B", got.Location)
}

func TestItemRepository_Update_NotFound(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := &model.Item{ID: 99999, Name: "Ghost", SKU: "G-001"}
	err := repo.Update(context.Background(), item)
	assert.True(t, errors.Is(err, model.ErrNotFound))
}

func TestItemRepository_Delete_OK(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Deletable", "D-001", 0)
	require.NoError(t, repo.Delete(context.Background(), item.ID))

	_, err := repo.GetByID(context.Background(), item.ID)
	assert.True(t, errors.Is(err, model.ErrNotFound))
}

func TestItemRepository_Delete_NotFound(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	err := repo.Delete(context.Background(), 99999)
	assert.True(t, errors.Is(err, model.ErrNotFound))
}

func TestItemRepository_StockIn_OK(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Stockable", "S-001", 0)
	require.NoError(t, repo.StockIn(context.Background(), item.ID, 100, "initial stock"))

	got, err := repo.GetByID(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Equal(t, 100, got.Quantity)
}

func TestItemRepository_StockIn_TransactionCommit(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Stockable2", "S-002", 0)
	require.NoError(t, repo.StockIn(context.Background(), item.ID, 100, "test note"))

	txns, err := repo.ListTransactions(context.Background(), item.ID)
	require.NoError(t, err)
	require.Len(t, txns, 1)
	assert.Equal(t, model.TransactionIn, txns[0].Type)
	assert.Equal(t, 100, txns[0].Quantity)
	assert.Equal(t, "test note", txns[0].Note)
}

func TestItemRepository_StockOut_OK(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Stockable3", "S-003", 100)
	require.NoError(t, repo.StockOut(context.Background(), item.ID, 30, "sell"))

	got, err := repo.GetByID(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Equal(t, 70, got.Quantity)

	txns, err := repo.ListTransactions(context.Background(), item.ID)
	require.NoError(t, err)
	require.Len(t, txns, 1)
	assert.Equal(t, model.TransactionOut, txns[0].Type)
}

func TestItemRepository_StockOut_InsufficientStock(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Scarce", "SC-001", 10)
	err := repo.StockOut(context.Background(), item.ID, 20, "over-sell")
	assert.True(t, errors.Is(err, model.ErrInsufficientStock))

	// quantity が変化していないことを確認
	got, err := repo.GetByID(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Equal(t, 10, got.Quantity)
}

func TestItemRepository_StockOut_NotFound(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	err := repo.StockOut(context.Background(), 99999, 1, "ghost")
	assert.True(t, errors.Is(err, model.ErrNotFound))
}

func TestItemRepository_ListTransactions_Empty(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "NoTxn", "NT-001", 0)
	txns, err := repo.ListTransactions(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Empty(t, txns)
}

func TestItemRepository_ListTransactions_Order(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewItemRepository(testDB)

	item := newItem(t, repo, "Busy", "B-999", 200)
	require.NoError(t, repo.StockIn(context.Background(), item.ID, 50, "restock"))
	require.NoError(t, repo.StockIn(context.Background(), item.ID, 30, "restock2"))
	require.NoError(t, repo.StockOut(context.Background(), item.ID, 10, "sell1"))

	txns, err := repo.ListTransactions(context.Background(), item.ID)
	require.NoError(t, err)
	assert.Len(t, txns, 3)
	// created_at DESC なので新しいものが先頭
	assert.True(t, txns[0].CreatedAt.Equal(txns[1].CreatedAt) || txns[0].CreatedAt.After(txns[1].CreatedAt))
}
