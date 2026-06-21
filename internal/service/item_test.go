package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/inventory-app/internal/model"
	"github.com/user/inventory-app/internal/service"
	"github.com/user/inventory-app/internal/testutil"
)

func newItemService(repo *testutil.MockItemRepository) service.ItemService {
	return service.NewItemService(repo)
}

func TestItemService_StockIn(t *testing.T) {
	tests := []struct {
		name      string
		qty       int
		repoErr   error
		wantErr   bool
		repoCall  bool
		errContains string
	}{
		{name: "正常_qty=5", qty: 5, repoCall: true},
		{name: "エラー_qty=0", qty: 0, repoCall: false, wantErr: true, errContains: "quantity must be positive"},
		{name: "エラー_qty=-1", qty: -1, repoCall: false, wantErr: true, errContains: "quantity must be positive"},
		{name: "repoエラー伝播", qty: 3, repoCall: true, repoErr: errors.New("db error"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			repo := &testutil.MockItemRepository{
				StockInFn: func(_ context.Context, _ int, _ int, _ string) error {
					called = true
					return tc.repoErr
				},
			}
			svc := newItemService(repo)
			err := svc.StockIn(context.Background(), 1, tc.qty, "")

			assert.Equal(t, tc.repoCall, called, "repo.StockIn 呼び出し有無")
			if tc.wantErr {
				require.Error(t, err)
				if tc.errContains != "" {
					assert.Contains(t, err.Error(), tc.errContains)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestItemService_StockOut(t *testing.T) {
	tests := []struct {
		name        string
		qty         int
		repoErr     error
		wantErr     bool
		repoCall    bool
		errContains string
	}{
		{name: "正常_qty=3", qty: 3, repoCall: true},
		{name: "エラー_qty=0", qty: 0, repoCall: false, wantErr: true, errContains: "quantity must be positive"},
		{name: "エラー_qty=-1", qty: -1, repoCall: false, wantErr: true, errContains: "quantity must be positive"},
		{name: "在庫不足_repoエラー伝播", qty: 5, repoCall: true, repoErr: model.ErrInsufficientStock, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			repo := &testutil.MockItemRepository{
				StockOutFn: func(_ context.Context, _ int, _ int, _ string) error {
					called = true
					return tc.repoErr
				},
			}
			svc := newItemService(repo)
			err := svc.StockOut(context.Background(), 1, tc.qty, "")

			assert.Equal(t, tc.repoCall, called, "repo.StockOut 呼び出し有無")
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestItemService_GetByID(t *testing.T) {
	t.Run("正常_itemを返す", func(t *testing.T) {
		want := &model.Item{ID: 1, Name: "Widget", SKU: "W-001"}
		repo := &testutil.MockItemRepository{
			GetByIDFn: func(_ context.Context, id int) (*model.Item, error) {
				assert.Equal(t, 1, id)
				return want, nil
			},
		}
		svc := newItemService(repo)
		got, err := svc.GetByID(context.Background(), 1)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("ErrNotFound_伝播", func(t *testing.T) {
		repo := &testutil.MockItemRepository{
			GetByIDFn: func(_ context.Context, _ int) (*model.Item, error) {
				return nil, model.ErrNotFound
			},
		}
		svc := newItemService(repo)
		_, err := svc.GetByID(context.Background(), 99)
		assert.True(t, errors.Is(err, model.ErrNotFound))
	})
}

func TestItemService_List(t *testing.T) {
	want := []*model.Item{
		{ID: 1, Name: "Item A", SKU: "A-001"},
		{ID: 2, Name: "Item B", SKU: "B-001"},
	}
	repo := &testutil.MockItemRepository{
		ListFn: func(_ context.Context) ([]*model.Item, error) {
			return want, nil
		},
	}
	svc := newItemService(repo)
	got, err := svc.List(context.Background())
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestItemService_Create(t *testing.T) {
	item := &model.Item{Name: "Widget", SKU: "W-001"}
	called := false
	repo := &testutil.MockItemRepository{
		CreateFn: func(_ context.Context, i *model.Item) error {
			called = true
			assert.Equal(t, item, i)
			return nil
		},
	}
	svc := newItemService(repo)
	err := svc.Create(context.Background(), item)
	require.NoError(t, err)
	assert.True(t, called)
}

func TestItemService_Update(t *testing.T) {
	item := &model.Item{ID: 1, Name: "Updated", SKU: "W-001"}
	called := false
	repo := &testutil.MockItemRepository{
		UpdateFn: func(_ context.Context, i *model.Item) error {
			called = true
			return nil
		},
	}
	svc := newItemService(repo)
	err := svc.Update(context.Background(), item)
	require.NoError(t, err)
	assert.True(t, called)
}

func TestItemService_Delete(t *testing.T) {
	called := false
	repo := &testutil.MockItemRepository{
		DeleteFn: func(_ context.Context, id int) error {
			called = true
			assert.Equal(t, 1, id)
			return nil
		},
	}
	svc := newItemService(repo)
	err := svc.Delete(context.Background(), 1)
	require.NoError(t, err)
	assert.True(t, called)
}

func TestItemService_History(t *testing.T) {
	want := []*model.StockTransaction{
		{ID: 1, ItemID: 1, Type: model.TransactionIn, Quantity: 100},
	}
	repo := &testutil.MockItemRepository{
		ListTransactionsFn: func(_ context.Context, itemID int) ([]*model.StockTransaction, error) {
			assert.Equal(t, 1, itemID)
			return want, nil
		},
	}
	svc := newItemService(repo)
	got, err := svc.History(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}
