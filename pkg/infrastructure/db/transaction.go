package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

var ErrNotFoundTx = errors.New("not found tx")

type Transaction interface {
	Begin(ctx context.Context) (context.Context, bool, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

func DoTransaction(ctx context.Context, tx Transaction, fn func(ctx context.Context) error) error {
	ctx, ok, err := tx.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	if !ok {
		if err := fn(ctx); err != nil {
			return fmt.Errorf("failed to execute function (tx has already begun): %w", err)
		}
		return nil
	}

	if err := fn(ctx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			if errors.Is(rbErr, ErrNotFoundTx) {
				slog.WarnContext(ctx, "failed to rollback transaction", "error", rbErr)
				return fmt.Errorf("failed to execute function: %w", err)
			}
		}
		return fmt.Errorf("failed to execute function: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
