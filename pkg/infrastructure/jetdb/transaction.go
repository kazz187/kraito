package jetdb

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	infradb "kraito/pkg/infrastructure/db"
)

type transactionKey struct {
	name string
}

type Tx struct {
	Tx *sql.Tx
	mu sync.Mutex
}

type Transaction struct {
	db   *sql.DB
	name string
}

func NewTransaction(sqlDB *sql.DB, name string) *Transaction {
	return &Transaction{db: sqlDB, name: name}
}

func (t *Transaction) Begin(ctx context.Context) (context.Context, bool, error) {
	if tx := t.txFromContext(ctx); tx != nil {
		return ctx, false, nil
	}
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return ctx, false, fmt.Errorf("failed to begin tx: %w", err)
	}
	return context.WithValue(ctx, transactionKey{name: t.name}, &Tx{Tx: tx}), true, nil
}

func (t *Transaction) Commit(ctx context.Context) error {
	tx := t.txFromContext(ctx)
	if tx == nil {
		return fmt.Errorf("tx object of %s not found: %w", t.name, infradb.ErrNotFoundTx)
	}

	tx.mu.Lock()
	defer tx.mu.Unlock()

	if tx.Tx == nil {
		return fmt.Errorf("tx of %s not found: %w", t.name, infradb.ErrNotFoundTx)
	}

	if err := tx.Tx.Commit(); err != nil {
		return fmt.Errorf("tx commit error: %w", err)
	}
	tx.Tx = nil
	return nil
}

func (t *Transaction) Rollback(ctx context.Context) error {
	tx := t.txFromContext(ctx)
	if tx == nil {
		return fmt.Errorf("tx object of %s not found: %w", t.name, infradb.ErrNotFoundTx)
	}

	tx.mu.Lock()
	defer tx.mu.Unlock()

	if tx.Tx == nil {
		return fmt.Errorf("tx of %s not found: %w", t.name, infradb.ErrNotFoundTx)
	}
	if err := tx.Tx.Rollback(); err != nil {
		return fmt.Errorf("tx rollback error: %w", err)
	}
	tx.Tx = nil
	return nil
}

func (t *Transaction) txFromContext(ctx context.Context) *Tx {
	tx := ctx.Value(transactionKey{name: t.name})
	if tx == nil {
		return nil
	}
	dbTx, ok := tx.(*Tx)
	if !ok {
		return nil
	}
	return dbTx
}
