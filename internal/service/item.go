package service

import (
	"context"
	"fmt"

	"github.com/user/inventory-app/internal/model"
	"github.com/user/inventory-app/internal/repository"
)

type ItemService interface {
	List(ctx context.Context) ([]*model.Item, error)
	Create(ctx context.Context, item *model.Item) error
	GetByID(ctx context.Context, id int) (*model.Item, error)
	Update(ctx context.Context, item *model.Item) error
	Delete(ctx context.Context, id int) error
	StockIn(ctx context.Context, itemID, qty int, note string) error
	StockOut(ctx context.Context, itemID, qty int, note string) error
	History(ctx context.Context, itemID int) ([]*model.StockTransaction, error)
}

type itemService struct {
	repo repository.ItemRepository
}

func NewItemService(repo repository.ItemRepository) ItemService {
	return &itemService{repo: repo}
}

func (s *itemService) List(ctx context.Context) ([]*model.Item, error) {
	return s.repo.List(ctx)
}

func (s *itemService) Create(ctx context.Context, item *model.Item) error {
	return s.repo.Create(ctx, item)
}

func (s *itemService) GetByID(ctx context.Context, id int) (*model.Item, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *itemService) Update(ctx context.Context, item *model.Item) error {
	return s.repo.Update(ctx, item)
}

func (s *itemService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *itemService) StockIn(ctx context.Context, itemID, qty int, note string) error {
	if qty <= 0 {
		return fmt.Errorf("quantity must be positive")
	}
	return s.repo.StockIn(ctx, itemID, qty, note)
}

func (s *itemService) StockOut(ctx context.Context, itemID, qty int, note string) error {
	if qty <= 0 {
		return fmt.Errorf("quantity must be positive")
	}
	return s.repo.StockOut(ctx, itemID, qty, note)
}

func (s *itemService) History(ctx context.Context, itemID int) ([]*model.StockTransaction, error) {
	return s.repo.ListTransactions(ctx, itemID)
}
