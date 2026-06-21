package model

import "time"

type TransactionType string

const (
	TransactionIn  TransactionType = "IN"
	TransactionOut TransactionType = "OUT"
)

type Item struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"       validate:"required"`
	SKU       string    `json:"sku"        validate:"required"`
	Quantity  int       `json:"quantity"`
	Location  string    `json:"location"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StockTransaction struct {
	ID        int             `json:"id"`
	ItemID    int             `json:"item_id"`
	Type      TransactionType `json:"type"`
	Quantity  int             `json:"quantity"`
	Note      string          `json:"note"`
	CreatedAt time.Time       `json:"created_at"`
}
