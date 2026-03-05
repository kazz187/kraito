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
	"kraito/internal/waveform"
	"kraito/pkg/infrastructure/jetdb"
)

type WaveformRepositoryImpl struct {
	db *jetdb.Jet
}

func NewWaveformRepositoryImpl(db *jetdb.Jet) waveform.WaveformRepository {
	return &WaveformRepositoryImpl{db: db}
}

func (r *WaveformRepositoryImpl) Upsert(ctx context.Context, w *waveform.Waveform) error {
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	m := model.Waveforms{
		AudioHash:    &w.AudioHash,
		OverviewData: w.OverviewData,
		SampleCount:  w.SampleCount,
		CreatedAt:    now,
	}

	stmt := table.Waveforms.INSERT(table.Waveforms.AllColumns).
		MODEL(m).
		ON_CONFLICT(table.Waveforms.AudioHash).
		DO_UPDATE(sqlite.SET(
			table.Waveforms.OverviewData.SET(table.Waveforms.EXCLUDED.OverviewData),
			table.Waveforms.SampleCount.SET(table.Waveforms.EXCLUDED.SampleCount),
		))

	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("upsert waveform: %w", err)
	}
	return nil
}

func (r *WaveformRepositoryImpl) FindByAudioHash(ctx context.Context, audioHash string) (*waveform.Waveform, error) {
	stmt := sqlite.SELECT(
		table.Waveforms.AllColumns,
	).FROM(
		table.Waveforms,
	).WHERE(
		table.Waveforms.AudioHash.EQ(sqlite.String(audioHash)),
	).LIMIT(1)

	var m model.Waveforms
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &m)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find waveform: %w", err)
	}

	hash := ""
	if m.AudioHash != nil {
		hash = *m.AudioHash
	}
	return &waveform.Waveform{
		AudioHash:    hash,
		OverviewData: m.OverviewData,
		SampleCount:  m.SampleCount,
	}, nil
}

func (r *WaveformRepositoryImpl) Exists(ctx context.Context, audioHash string) (bool, error) {
	stmt := sqlite.SELECT(sqlite.COUNT(sqlite.STAR).AS("count")).
		FROM(table.Waveforms).
		WHERE(table.Waveforms.AudioHash.EQ(sqlite.String(audioHash)))

	var result struct{ Count int64 }
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &result)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("waveform exists: %w", err)
	}
	return result.Count > 0, nil
}
