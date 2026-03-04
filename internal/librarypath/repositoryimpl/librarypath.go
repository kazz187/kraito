package repositoryimpl

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-jet/jet/v2/qrm"
	"github.com/go-jet/jet/v2/sqlite"

	"kraito/internal/gen/jet/kraito/model"
	"kraito/internal/gen/jet/kraito/table"
	"kraito/internal/librarypath"
	"kraito/pkg/infrastructure/jetdb"
)

type LibraryPathRepositoryImpl struct {
	db *jetdb.Jet
}

func NewLibraryPathRepositoryImpl(db *jetdb.Jet) librarypath.LibraryPathRepository {
	return &LibraryPathRepositoryImpl{db: db}
}

func (r *LibraryPathRepositoryImpl) Create(ctx context.Context, path string) error {
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	m := model.LibraryPaths{
		Path:      path,
		Enabled:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}

	stmt := table.LibraryPaths.INSERT(
		table.LibraryPaths.Path,
		table.LibraryPaths.Enabled,
		table.LibraryPaths.CreatedAt,
		table.LibraryPaths.UpdatedAt,
	).MODEL(m)

	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("create library path: %w", err)
	}
	return nil
}

func (r *LibraryPathRepositoryImpl) Delete(ctx context.Context, id int32) error {
	stmt := table.LibraryPaths.DELETE().WHERE(
		table.LibraryPaths.ID.EQ(sqlite.Int32(id)),
	)
	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("delete library path: %w", err)
	}
	return nil
}

func (r *LibraryPathRepositoryImpl) List(ctx context.Context) ([]*librarypath.LibraryPath, error) {
	stmt := sqlite.SELECT(
		table.LibraryPaths.AllColumns,
	).FROM(
		table.LibraryPaths,
	).ORDER_BY(
		table.LibraryPaths.Path.ASC(),
	)

	var models []model.LibraryPaths
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &models)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("list library paths: %w", err)
	}

	return toEntities(models), nil
}

func (r *LibraryPathRepositoryImpl) ListEnabled(ctx context.Context) ([]*librarypath.LibraryPath, error) {
	stmt := sqlite.SELECT(
		table.LibraryPaths.AllColumns,
	).FROM(
		table.LibraryPaths,
	).WHERE(
		table.LibraryPaths.Enabled.EQ(sqlite.Int32(1)),
	).ORDER_BY(
		table.LibraryPaths.Path.ASC(),
	)

	var models []model.LibraryPaths
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &models)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("list enabled library paths: %w", err)
	}

	return toEntities(models), nil
}

func toEntity(m *model.LibraryPaths) *librarypath.LibraryPath {
	lp := &librarypath.LibraryPath{
		Path:      m.Path,
		Enabled:   m.Enabled,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if m.ID != nil {
		lp.ID = *m.ID
	}
	return lp
}

func toEntities(models []model.LibraryPaths) []*librarypath.LibraryPath {
	entities := make([]*librarypath.LibraryPath, len(models))
	for i := range models {
		entities[i] = toEntity(&models[i])
	}
	return entities
}
