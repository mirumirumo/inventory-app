package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/inventory-app/internal/handler"
	"github.com/user/inventory-app/internal/model"
	"github.com/user/inventory-app/internal/testutil"
)

// newItemRequest は JSON ボディ付きの *http.Request を生成するヘルパー。
func newItemRequest(t *testing.T, method, path string, body any) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	r := httptest.NewRequest(method, path, &buf)
	r.Header.Set("Content-Type", "application/json")
	return r
}

// newItemServer は ItemHandler のルーティングを Echo に登録したテスト用サーバを返す。
func newItemServer(h *handler.ItemHandler) *echo.Echo {
	e := echo.New()
	e.Validator = handler.NewValidator()
	e.GET("/items", h.List)
	e.POST("/items", h.Create)
	e.GET("/items/:id", h.Get)
	e.PUT("/items/:id", h.Update)
	e.DELETE("/items/:id", h.Delete)
	e.POST("/items/:id/stock-in", h.StockIn)
	e.POST("/items/:id/stock-out", h.StockOut)
	e.GET("/items/:id/history", h.History)
	return e
}

// --- List ---

func TestItemHandler_List_OK(t *testing.T) {
	items := []*model.Item{
		{ID: 1, Name: "Item A", SKU: "A-001"},
		{ID: 2, Name: "Item B", SKU: "B-001"},
	}
	svc := &testutil.MockItemService{
		ListFn: func(_ context.Context) ([]*model.Item, error) { return items, nil },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items", nil))

	assert.Equal(t, http.StatusOK, w.Code)
	var got []*model.Item
	require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
	assert.Len(t, got, 2)
}

func TestItemHandler_List_ServiceError(t *testing.T) {
	svc := &testutil.MockItemService{
		ListFn: func(_ context.Context) ([]*model.Item, error) { return nil, errors.New("db down") },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items", nil))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// --- Create ---

func TestItemHandler_Create_OK(t *testing.T) {
	svc := &testutil.MockItemService{
		CreateFn: func(_ context.Context, item *model.Item) error {
			item.ID = 1
			return nil
		},
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/items", map[string]any{
		"name": "Widget", "sku": "W-001", "quantity": 10,
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestItemHandler_Create_MissingName(t *testing.T) {
	svc := &testutil.MockItemService{}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/items", map[string]any{"sku": "W-001"})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestItemHandler_Create_MissingSKU(t *testing.T) {
	svc := &testutil.MockItemService{}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/items", map[string]any{"name": "Widget"})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestItemHandler_Create_InvalidJSON(t *testing.T) {
	svc := &testutil.MockItemService{}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/items", bytes.NewBufferString("not-json"))
	r.Header.Set("Content-Type", "application/json")
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- Get ---

func TestItemHandler_Get_OK(t *testing.T) {
	want := &model.Item{ID: 1, Name: "Widget", SKU: "W-001"}
	svc := &testutil.MockItemService{
		GetByIDFn: func(_ context.Context, id int) (*model.Item, error) {
			assert.Equal(t, 1, id)
			return want, nil
		},
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items/1", nil))
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestItemHandler_Get_NotFound(t *testing.T) {
	svc := &testutil.MockItemService{
		GetByIDFn: func(_ context.Context, _ int) (*model.Item, error) { return nil, model.ErrNotFound },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items/99", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestItemHandler_Get_InvalidID(t *testing.T) {
	svc := &testutil.MockItemService{}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items/abc", nil))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- Update ---

func TestItemHandler_Update_OK(t *testing.T) {
	svc := &testutil.MockItemService{
		UpdateFn: func(_ context.Context, _ *model.Item) error { return nil },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPut, "/items/1", map[string]any{
		"name": "Updated", "sku": "W-001",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestItemHandler_Update_NotFound(t *testing.T) {
	svc := &testutil.MockItemService{
		UpdateFn: func(_ context.Context, _ *model.Item) error { return model.ErrNotFound },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPut, "/items/1", map[string]any{
		"name": "Updated", "sku": "W-001",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestItemHandler_Update_InvalidBody(t *testing.T) {
	svc := &testutil.MockItemService{}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	// name が空 → バリデーション失敗
	r := newItemRequest(t, http.MethodPut, "/items/1", map[string]any{"sku": "W-001"})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- Delete ---

func TestItemHandler_Delete_OK(t *testing.T) {
	svc := &testutil.MockItemService{
		DeleteFn: func(_ context.Context, _ int) error { return nil },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/items/1", nil))
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestItemHandler_Delete_NotFound(t *testing.T) {
	svc := &testutil.MockItemService{
		DeleteFn: func(_ context.Context, _ int) error { return model.ErrNotFound },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/items/1", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- StockIn ---

func TestItemHandler_StockIn_OK(t *testing.T) {
	svc := &testutil.MockItemService{
		StockInFn: func(_ context.Context, _ int, _ int, _ string) error { return nil },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, newItemRequest(t, http.MethodPost, "/items/1/stock-in", map[string]any{"quantity": 5}))
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestItemHandler_StockIn_InvalidQty(t *testing.T) {
	svc := &testutil.MockItemService{}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, newItemRequest(t, http.MethodPost, "/items/1/stock-in", map[string]any{"quantity": 0}))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestItemHandler_StockIn_NotFound(t *testing.T) {
	svc := &testutil.MockItemService{
		StockInFn: func(_ context.Context, _ int, _ int, _ string) error { return model.ErrNotFound },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, newItemRequest(t, http.MethodPost, "/items/1/stock-in", map[string]any{"quantity": 5}))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- StockOut ---

func TestItemHandler_StockOut_OK(t *testing.T) {
	svc := &testutil.MockItemService{
		StockOutFn: func(_ context.Context, _ int, _ int, _ string) error { return nil },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, newItemRequest(t, http.MethodPost, "/items/1/stock-out", map[string]any{"quantity": 2}))
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestItemHandler_StockOut_InsufficientStock(t *testing.T) {
	svc := &testutil.MockItemService{
		StockOutFn: func(_ context.Context, _ int, _ int, _ string) error { return model.ErrInsufficientStock },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, newItemRequest(t, http.MethodPost, "/items/1/stock-out", map[string]any{"quantity": 2}))
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestItemHandler_StockOut_NotFound(t *testing.T) {
	svc := &testutil.MockItemService{
		StockOutFn: func(_ context.Context, _ int, _ int, _ string) error { return model.ErrNotFound },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, newItemRequest(t, http.MethodPost, "/items/1/stock-out", map[string]any{"quantity": 2}))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- History ---

func TestItemHandler_History_OK(t *testing.T) {
	txns := []*model.StockTransaction{
		{ID: 1, ItemID: 1, Type: model.TransactionIn, Quantity: 100},
		{ID: 2, ItemID: 1, Type: model.TransactionOut, Quantity: 30},
		{ID: 3, ItemID: 1, Type: model.TransactionIn, Quantity: 50},
	}
	svc := &testutil.MockItemService{
		HistoryFn: func(_ context.Context, _ int) ([]*model.StockTransaction, error) { return txns, nil },
	}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items/1/history", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	var got []*model.StockTransaction
	require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
	assert.Len(t, got, 3)
}

func TestItemHandler_History_InvalidID(t *testing.T) {
	svc := &testutil.MockItemService{}
	e := newItemServer(handler.NewItemHandler(svc))
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items/abc/history", nil))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
