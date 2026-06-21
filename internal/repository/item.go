package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/user/inventory-app/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ItemRepository interface {
	List(ctx context.Context) ([]*model.Item, error)
	Create(ctx context.Context, item *model.Item) error
	GetByID(ctx context.Context, id int) (*model.Item, error)
	Update(ctx context.Context, item *model.Item) error
	Delete(ctx context.Context, id int) error
	StockIn(ctx context.Context, itemID, qty int, note string) error
	StockOut(ctx context.Context, itemID, qty int, note string) error
	ListTransactions(ctx context.Context, itemID int) ([]*model.StockTransaction, error)
}

type itemRepository struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) List(ctx context.Context) ([]*model.Item, error) {
	items := []*model.Item{}
	if err := r.db.WithContext(ctx).Order("id").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("List: %w", err)
	}
	return items, nil
}

func (r *itemRepository) Create(ctx context.Context, item *model.Item) error {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("Create: %w", err)
	}
	return nil
}

func (r *itemRepository) GetByID(ctx context.Context, id int) (*model.Item, error) {
	var item model.Item
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("GetByID: %w", err)
	}
	return &item, nil
}

// Update は name, sku, location, updated_at のみを更新する（quantity と created_at は不変）。
// map[string]interface{} を使うのは Updates(struct) がゼロ値（空文字 Location）を無視するため。
func (r *itemRepository) Update(ctx context.Context, item *model.Item) error {
	result := r.db.WithContext(ctx).Model(&model.Item{}).
		Where("id = ?", item.ID).
		Updates(map[string]any{
			"name":       item.Name,
			"sku":        item.SKU,
			"location":   item.Location,
			"updated_at": time.Now(),
		})
	if result.Error != nil {
		return fmt.Errorf("Update: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *itemRepository) Delete(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&model.Item{}, id)
	if result.Error != nil {
		return fmt.Errorf("Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *itemRepository) StockIn(ctx context.Context, itemID, qty int, note string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(
			`UPDATE items SET quantity = quantity + ?, updated_at = NOW() WHERE id = ?`,
			qty, itemID,
		).Error; err != nil {
			return fmt.Errorf("StockIn update: %w", err)
		}
		txn := &model.StockTransaction{
			ItemID:   itemID,
			Type:     model.TransactionIn,
			Quantity: qty,
			Note:     note,
		}
		if err := tx.Create(txn).Error; err != nil {
			return fmt.Errorf("StockIn insert: %w", err)
		}
		return nil
	})
}

func (r *itemRepository) StockOut(ctx context.Context, itemID, qty int, note string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item model.Item
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("quantity").
			First(&item, itemID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrNotFound
			}
			return fmt.Errorf("StockOut select: %w", err)
		}
		if item.Quantity < qty {
			return model.ErrInsufficientStock
		}
		if err := tx.Exec(
			`UPDATE items SET quantity = quantity - ?, updated_at = NOW() WHERE id = ?`,
			qty, itemID,
		).Error; err != nil {
			return fmt.Errorf("StockOut update: %w", err)
		}
		txn := &model.StockTransaction{
			ItemID:   itemID,
			Type:     model.TransactionOut,
			Quantity: qty,
			Note:     note,
		}
		if err := tx.Create(txn).Error; err != nil {
			return fmt.Errorf("StockOut insert: %w", err)
		}
		return nil
	})
}

func (r *itemRepository) ListTransactions(ctx context.Context, itemID int) ([]*model.StockTransaction, error) {
	txns := []*model.StockTransaction{}
	if err := r.db.WithContext(ctx).
		Where("item_id = ?", itemID).
		Order("created_at DESC").
		Find(&txns).Error; err != nil {
		return nil, fmt.Errorf("ListTransactions: %w", err)
	}
	return txns, nil
}
