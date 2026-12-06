package database

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNewTxManager(t *testing.T) {
	pool := &pgxpool.Pool{}
	manager := NewTxManager(pool)

	if manager == nil {
		t.Fatal("expected transaction manager, got nil")
	}

	if manager.pool != pool {
		t.Fatal("transaction manager pool does not match")
	}
}
