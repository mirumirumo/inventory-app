package testutil

import (
	"context"

	"github.com/user/inventory-app/internal/model"
)

// MockItemRepository は ItemRepository インターフェースのモック実装。
// 各フィールドにテストケース固有の関数を代入して使用する。
type MockItemRepository struct {
	ListFn             func(ctx context.Context) ([]*model.Item, error)
	CreateFn           func(ctx context.Context, item *model.Item) error
	GetByIDFn          func(ctx context.Context, id int) (*model.Item, error)
	UpdateFn           func(ctx context.Context, item *model.Item) error
	DeleteFn           func(ctx context.Context, id int) error
	StockInFn          func(ctx context.Context, itemID, qty int, note string) error
	StockOutFn         func(ctx context.Context, itemID, qty int, note string) error
	ListTransactionsFn func(ctx context.Context, itemID int) ([]*model.StockTransaction, error)
}

func (m *MockItemRepository) List(ctx context.Context) ([]*model.Item, error) {
	return m.ListFn(ctx)
}

func (m *MockItemRepository) Create(ctx context.Context, item *model.Item) error {
	return m.CreateFn(ctx, item)
}

func (m *MockItemRepository) GetByID(ctx context.Context, id int) (*model.Item, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *MockItemRepository) Update(ctx context.Context, item *model.Item) error {
	return m.UpdateFn(ctx, item)
}

func (m *MockItemRepository) Delete(ctx context.Context, id int) error {
	return m.DeleteFn(ctx, id)
}

func (m *MockItemRepository) StockIn(ctx context.Context, itemID, qty int, note string) error {
	return m.StockInFn(ctx, itemID, qty, note)
}

func (m *MockItemRepository) StockOut(ctx context.Context, itemID, qty int, note string) error {
	return m.StockOutFn(ctx, itemID, qty, note)
}

func (m *MockItemRepository) ListTransactions(ctx context.Context, itemID int) ([]*model.StockTransaction, error) {
	return m.ListTransactionsFn(ctx, itemID)
}
