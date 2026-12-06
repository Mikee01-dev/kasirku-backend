package repository

import (
	"context"
	"errors"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/jackc/pgx/v5"
)

type transactionRepository struct{}

func NewTransactionRepository() model.TransactionRepository {
	return &transactionRepository{}
}

// LockProduct mengunci baris produk selama transaksi berlangsung.
func (r *transactionRepository) LockProduct(
	ctx context.Context,
	tx pgx.Tx,
	productID int64,
) (*model.Product, error) {
	const query = `
		SELECT id, sku, name, category, price, stock,
		       is_active, created_at, updated_at
		FROM products
		WHERE id = $1
		FOR UPDATE`

	var product model.Product

	err := tx.QueryRow(ctx, query, productID).Scan(
		&product.ID,
		&product.SKU,
		&product.Name,
		&product.Category,
		&product.Price,
		&product.Stock,
		&product.IsActive,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrProductNotFound
		}
		return nil, err
	}

	return &product, nil
}

// UpdateStock mengurangi stok produk.
func (r *transactionRepository) UpdateStock(
	ctx context.Context,
	tx pgx.Tx,
	productID int64,
	quantity int,
) error {
	const query = `
		UPDATE products
		SET stock = stock - $1,
		    updated_at = NOW()
		WHERE id = $2 AND stock >= $1`

	tag, err := tx.Exec(ctx, query, quantity, productID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return model.ErrInsufficientStock
	}

	return nil
}

// Create menyimpan transaksi utama.
func (r *transactionRepository) Create(
	ctx context.Context,
	tx pgx.Tx,
	transaction *model.Transaction,
) error {
	const query = `
		INSERT INTO transactions
			(user_id, total_amount, payment_method, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	return tx.QueryRow(
		ctx,
		query,
		transaction.UserID,
		transaction.TotalAmount,
		transaction.PaymentMethod,
		transaction.Status,
	).Scan(
		&transaction.ID,
		&transaction.CreatedAt,
	)
}

// CreateItems menyimpan detail item transaksi.
func (r *transactionRepository) CreateItems(
	ctx context.Context,
	tx pgx.Tx,
	items []model.TransactionItem,
) error {
	const query = `
		INSERT INTO transaction_items
			(transaction_id, product_id, quantity, subtotal)
		VALUES ($1, $2, $3, $4)`

	for _, item := range items {
		_, err := tx.Exec(
			ctx,
			query,
			item.TransactionID,
			item.ProductID,
			item.Quantity,
			item.Subtotal,
		)

		if err != nil {
			return err
		}
	}

	return nil
}
