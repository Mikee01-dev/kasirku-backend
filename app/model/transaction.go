package model

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Transaction struct {
	ID            int64             `json:"id"`
	UserID        int64             `json:"user_id"`
	TotalAmount   int64             `json:"total_amount"`
	PaymentMethod string            `json:"payment_method"`
	Status        string            `json:"status"`
	CreatedAt     time.Time         `json:"created_at"`
	Items         []TransactionItem `json:"items"`
}

type TransactionItem struct {
	ID            int64 `json:"id"`
	TransactionID int64 `json:"transaction_id"`
	ProductID     int64 `json:"product_id"`
	Quantity      int   `json:"quantity"`
	Subtotal      int64 `json:"subtotal"`
}

type TransactionRepository interface {
	LockProduct(ctx context.Context, tx pgx.Tx, productID int64) (*Product, error)
	UpdateStock(ctx context.Context, tx pgx.Tx, productID int64, quantity int) error
	Create(ctx context.Context, tx pgx.Tx, transaction *Transaction) error
	CreateItems(ctx context.Context, tx pgx.Tx, items []TransactionItem) error
}
