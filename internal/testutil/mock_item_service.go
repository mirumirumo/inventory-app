package testutil

import (
	"context"

	"github.com/user/inventory-app/internal/model"
)

// MockItemService は ItemService インターフェースのモック実装。
type MockItemService struct {
	ListFn     func(ctx context.Context) ([]*model.Item, error)
	CreateFn   func(ctx context.Context, item *model.Item) error
	GetByIDFn  func(ctx context.Context, id int) (*model.Item, error)
	UpdateFn   func(ctx context.Context, item *model.Item) error
	DeleteFn   func(ctx context.Context, id int) error
	StockInFn  func(ctx context.Context, itemID, qty int, note string) error
	StockOutFn func(ctx context.Context, itemID, qty int, note string) error
	HistoryFn  func(ctx context.Context, itemID int) ([]*model.StockTransaction, error)
}

func (m *MockItemService) List(ctx context.Context) ([]*model.Item, error) {
	return m.ListFn(ctx)
}

func (m *MockItemService) Create(ctx context.Context, item *model.Item) error {
	return m.CreateFn(ctx, item)
}

func (m *MockItemService) GetByID(ctx context.Context, id int) (*model.Item, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *MockItemService) Update(ctx context.Context, item *model.Item) error {
	return m.UpdateFn(ctx, item)
}

func (m *MockItemService) Delete(ctx context.Context, id int) error {
	return m.DeleteFn(ctx, id)
}

func (m *MockItemService) StockIn(ctx context.Context, itemID, qty int, note string) error {
	return m.StockInFn(ctx, itemID, qty, note)
}

func (m *MockItemService) StockOut(ctx context.Context, itemID, qty int, note string) error {
	return m.StockOutFn(ctx, itemID, qty, note)
}

func (m *MockItemService) History(ctx context.Context, itemID int) ([]*model.StockTransaction, error) {
	return m.HistoryFn(ctx, itemID)
}
