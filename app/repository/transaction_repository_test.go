package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v3"
)

func newMockTx(t *testing.T) pgxmock.PgxPoolIface {
	t.Helper()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}

	t.Cleanup(mock.Close)
	return mock
}

func TestLockProduct(t *testing.T) {
	ctx := context.Background()
	repo := NewTransactionRepository()

	const query = `SELECT id, sku, name, category, price, stock, is_active, created_at, updated_at FROM products WHERE id = $1 FOR UPDATE`

	t.Run("product found", func(t *testing.T) {
		mock := newMockTx(t)
		now := time.Now()

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WithArgs(int64(1)).
			WillReturnRows(mock.NewRows([]string{
				"id", "sku", "name", "category", "price",
				"stock", "is_active", "created_at", "updated_at",
			}).AddRow(
				int64(1), "SKU001", "Product A", "Food",
				float64(10000), 10, true, now, now,
			))

		product, err := repo.LockProduct(ctx, mock, 1)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if product.ID != 1 {
			t.Errorf("got ID %d, want 1", product.ID)
		}
		if product.Stock != 10 {
			t.Errorf("got stock %d, want 10", product.Stock)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	t.Run("product not found", func(t *testing.T) {
		mock := newMockTx(t)

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WithArgs(int64(99)).
			WillReturnRows(mock.NewRows([]string{
				"id", "sku", "name", "category", "price",
				"stock", "is_active", "created_at", "updated_at",
			}))

		product, err := repo.LockProduct(ctx, mock, 99)

		if product != nil {
			t.Errorf("expected nil product")
		}
		if !errors.Is(err, model.ErrProductNotFound) {
			t.Errorf("got error %v, want ErrProductNotFound", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})
}

func TestUpdateStock(t *testing.T) {
	ctx := context.Background()
	repo := NewTransactionRepository()

	const query = `UPDATE products SET stock = stock - $1, updated_at = NOW() WHERE id = $2 AND stock >= $1`

	t.Run("stock updated", func(t *testing.T) {
		mock := newMockTx(t)

		mock.ExpectExec(regexp.QuoteMeta(query)).
			WithArgs(2, int64(1)).
			WillReturnResult(pgconn.NewCommandTag("UPDATE 1"))

		err := repo.UpdateStock(ctx, mock, 1, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	t.Run("insufficient stock", func(t *testing.T) {
		mock := newMockTx(t)

		mock.ExpectExec(regexp.QuoteMeta(query)).
			WithArgs(5, int64(1)).
			WillReturnResult(pgconn.NewCommandTag("UPDATE 0"))

		err := repo.UpdateStock(ctx, mock, 1, 5)
		if !errors.Is(err, model.ErrInsufficientStock) {
			t.Errorf("got error %v, want ErrInsufficientStock", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})
}

func TestCreateTransaction(t *testing.T) {
	ctx := context.Background()
	repo := NewTransactionRepository()
	mock := newMockTx(t)

	now := time.Now()
	transaction := &model.Transaction{
		UserID:        1,
		TotalAmount:   20000,
		PaymentMethod: "cash",
		Status:        "success",
	}

	const query = `INSERT INTO transactions (user_id, total_amount, payment_method, status) VALUES ($1, $2, $3, $4) RETURNING id, created_at`

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(int64(1), int64(20000), "cash", "success").
		WillReturnRows(mock.NewRows([]string{"id", "created_at"}).
			AddRow(int64(10), now))

	err := repo.Create(ctx, mock, transaction)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if transaction.ID != 10 {
		t.Errorf("got ID %d, want 10", transaction.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestCreateItems(t *testing.T) {
	ctx := context.Background()
	repo := NewTransactionRepository()
	mock := newMockTx(t)

	const query = `INSERT INTO transaction_items (transaction_id, product_id, quantity, subtotal) VALUES ($1, $2, $3, $4)`

	items := []model.TransactionItem{
		{TransactionID: 10, ProductID: 1, Quantity: 2, Subtotal: 20000},
		{TransactionID: 10, ProductID: 2, Quantity: 1, Subtotal: 15000},
	}

	for _, item := range items {
		mock.ExpectExec(regexp.QuoteMeta(query)).
			WithArgs(item.TransactionID, item.ProductID, item.Quantity, item.Subtotal).
			WillReturnResult(pgconn.NewCommandTag("INSERT 0 1"))
	}

	err := repo.CreateItems(ctx, mock, items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
