package jetdb

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-jet/jet/v2/qrm"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

type Jet struct {
	db          *sql.DB
	Transaction *Transaction
}

func NewJet(dbPath string) (*Jet, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	db, err := sql.Open("sqlite3", "file:"+dbPath+"?_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("set journal mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	return &Jet{
		db:          db,
		Transaction: NewTransaction(db, "kraito"),
	}, nil
}

func NewJetTest(db *sql.DB) *Jet {
	return &Jet{
		db:          db,
		Transaction: NewTransaction(db, "kraito"),
	}
}

func (j *Jet) Close() error {
	return j.db.Close()
}

func (j *Jet) DB() *sql.DB {
	return j.db
}

func (j *Jet) TxOrDB(ctx context.Context) qrm.DB {
	if tx := j.Transaction.txFromContext(ctx); tx != nil && tx.Tx != nil {
		return tx.Tx
	}
	return j.db
}

func (j *Jet) Begin(ctx context.Context) (context.Context, bool, error) {
	return j.Transaction.Begin(ctx)
}

func (j *Jet) Commit(ctx context.Context) error {
	return j.Transaction.Commit(ctx)
}

func (j *Jet) Rollback(ctx context.Context) error {
	return j.Transaction.Rollback(ctx)
}
