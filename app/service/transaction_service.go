package service

import (
	"context"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/Mikee01-dev/kasirku-backend/database"
	"github.com/jackc/pgx/v5"
)

type TransactionService struct {
	repo      model.TransactionRepository
	txManager *database.TxManager
}

func NewTransactionService(repo model.TransactionRepository, tm *database.TxManager) *TransactionService {
	return &TransactionService{
		repo:      repo,
		txManager: tm,
	}
}

func (s *TransactionService) CreateTransaction(ctx context.Context, transaction *model.Transaction) error {
	return s.txManager.WithTransaction(ctx, func(tx pgx.Tx) error {
		var totalAmount int64 = 0

		for i := range transaction.Items {
			item := &transaction.Items[i]

			// 1. Kunci produk (Anti bentrok)
			product, err := s.repo.LockProduct(ctx, tx, item.ProductID)
			if err != nil {
				return err
			}

			// 2. Cek stok
			if product.Stock < item.Quantity {
				return model.ErrInsufficientStock
			}

			// 3. Hitung subtotal
			item.Subtotal = int64(product.Price) * int64(item.Quantity)
			totalAmount += item.Subtotal

			// 4. Kurangi stok
			if err := s.repo.UpdateStock(ctx, tx, item.ProductID, item.Quantity); err != nil {
				return err
			}
		}

		// 5. Simpan transaksi (Set Total & Status)
		transaction.TotalAmount = totalAmount
		
		// KITA TAMBAHIN INI BIAR STATUS & PAYMENT METHOD NGGAK KOSONG
		if transaction.Status == "" {
			transaction.Status = "success"
		}
		if transaction.PaymentMethod == "" {
			transaction.PaymentMethod = "cash"
		}

		if err := s.repo.Create(ctx, tx, transaction); err != nil {
			return err
		}

		// 6. Simpan detail items
		for i := range transaction.Items {
			transaction.Items[i].TransactionID = transaction.ID
		}
		if err := s.repo.CreateItems(ctx, tx, transaction.Items); err != nil {
			return err
		}

		return nil // Commit
	})
}