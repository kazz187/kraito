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
	"kraito/internal/track"
	"kraito/pkg/infrastructure/jetdb"
)

type TrackRepositoryImpl struct {
	db *jetdb.Jet
}

func NewTrackRepositoryImpl(db *jetdb.Jet) track.TrackRepository {
	return &TrackRepositoryImpl{db: db}
}

func (r *TrackRepositoryImpl) UpsertTrack(ctx context.Context, t *track.Track) error {
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	m := toTrackModel(t)
	m.CreatedAt = now
	m.UpdatedAt = now

	stmt := table.Tracks.INSERT(table.Tracks.AllColumns).
		MODEL(m).
		ON_CONFLICT(table.Tracks.AudioHash).
		DO_UPDATE(sqlite.SET(
			table.Tracks.DurationMs.SET(table.Tracks.EXCLUDED.DurationMs),
			table.Tracks.UpdatedAt.SET(sqlite.String(now)),
		))

	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("upsert track: %w", err)
	}
	return nil
}

func (r *TrackRepositoryImpl) UpsertTrackFile(ctx context.Context, tf *track.TrackFile) error {
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	m := toTrackFileModel(tf)
	m.CreatedAt = now

	stmt := table.TrackFiles.INSERT(table.TrackFiles.MutableColumns).
		MODEL(m).
		ON_CONFLICT(table.TrackFiles.FilePath).
		DO_UPDATE(sqlite.SET(
			table.TrackFiles.AudioHash.SET(table.TrackFiles.EXCLUDED.AudioHash),
			table.TrackFiles.FileName.SET(table.TrackFiles.EXCLUDED.FileName),
			table.TrackFiles.FileSize.SET(table.TrackFiles.EXCLUDED.FileSize),
			table.TrackFiles.FileModifiedAt.SET(table.TrackFiles.EXCLUDED.FileModifiedAt),
			table.TrackFiles.Title.SET(table.TrackFiles.EXCLUDED.Title),
			table.TrackFiles.Artist.SET(table.TrackFiles.EXCLUDED.Artist),
			table.TrackFiles.Album.SET(table.TrackFiles.EXCLUDED.Album),
			table.TrackFiles.AlbumArtist.SET(table.TrackFiles.EXCLUDED.AlbumArtist),
			table.TrackFiles.Genre.SET(table.TrackFiles.EXCLUDED.Genre),
			table.TrackFiles.Year.SET(table.TrackFiles.EXCLUDED.Year),
			table.TrackFiles.TrackNumber.SET(table.TrackFiles.EXCLUDED.TrackNumber),
			table.TrackFiles.Bpm.SET(table.TrackFiles.EXCLUDED.Bpm),
			table.TrackFiles.Key.SET(table.TrackFiles.EXCLUDED.Key),
			table.TrackFiles.Bitrate.SET(table.TrackFiles.EXCLUDED.Bitrate),
			table.TrackFiles.SampleRate.SET(table.TrackFiles.EXCLUDED.SampleRate),
			table.TrackFiles.Channels.SET(table.TrackFiles.EXCLUDED.Channels),
			table.TrackFiles.Comment.SET(table.TrackFiles.EXCLUDED.Comment),
			table.TrackFiles.Label.SET(table.TrackFiles.EXCLUDED.Label),
			table.TrackFiles.Remixer.SET(table.TrackFiles.EXCLUDED.Remixer),
			table.TrackFiles.HasArtwork.SET(table.TrackFiles.EXCLUDED.HasArtwork),
		))

	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("upsert track file: %w", err)
	}
	return nil
}

func (r *TrackRepositoryImpl) FindByAudioHash(ctx context.Context, audioHash string) (*track.Track, error) {
	stmt := sqlite.SELECT(
		table.Tracks.AllColumns,
	).FROM(
		table.Tracks,
	).WHERE(
		table.Tracks.AudioHash.EQ(sqlite.String(audioHash)),
	).LIMIT(1)

	var m model.Tracks
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &m)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find track by audio hash: %w", err)
	}
	return toTrackEntity(&m), nil
}

func (r *TrackRepositoryImpl) Search(ctx context.Context, query string, offset, limit int32) ([]*track.TrackWithFile, error) {
	pattern := "%" + query + "%"
	stmt := sqlite.SELECT(
		table.Tracks.AllColumns,
		table.TrackFiles.AllColumns,
	).FROM(
		table.TrackFiles.INNER_JOIN(table.Tracks,
			table.TrackFiles.AudioHash.EQ(table.Tracks.AudioHash)),
	).WHERE(
		table.TrackFiles.Title.LIKE(sqlite.String(pattern)).OR(
			table.TrackFiles.Artist.LIKE(sqlite.String(pattern))).OR(
			table.TrackFiles.Album.LIKE(sqlite.String(pattern))).OR(
			table.TrackFiles.FileName.LIKE(sqlite.String(pattern))),
	).ORDER_BY(
		table.TrackFiles.Artist.ASC(),
		table.TrackFiles.Title.ASC(),
	).LIMIT(int64(limit)).OFFSET(int64(offset))

	var results []struct {
		model.Tracks
		model.TrackFiles
	}
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &results)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("search tracks: %w", err)
	}

	entities := make([]*track.TrackWithFile, len(results))
	for i, r := range results {
		entities[i] = toTrackWithFile(&r.Tracks, &r.TrackFiles)
	}
	return entities, nil
}

func (r *TrackRepositoryImpl) List(ctx context.Context, offset, limit int32) ([]*track.TrackWithFile, error) {
	stmt := sqlite.SELECT(
		table.Tracks.AllColumns,
		table.TrackFiles.AllColumns,
	).FROM(
		table.TrackFiles.INNER_JOIN(table.Tracks,
			table.TrackFiles.AudioHash.EQ(table.Tracks.AudioHash)),
	).ORDER_BY(
		table.TrackFiles.Artist.ASC(),
		table.TrackFiles.Title.ASC(),
	).LIMIT(int64(limit)).OFFSET(int64(offset))

	var results []struct {
		model.Tracks
		model.TrackFiles
	}
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &results)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("list tracks: %w", err)
	}

	entities := make([]*track.TrackWithFile, len(results))
	for i, r := range results {
		entities[i] = toTrackWithFile(&r.Tracks, &r.TrackFiles)
	}
	return entities, nil
}

func (r *TrackRepositoryImpl) GetDuplicates(ctx context.Context) ([]track.DuplicateGroup, error) {
	// Find audio_hashes that have multiple track_files
	stmt := sqlite.SELECT(
		table.Tracks.AllColumns,
		table.TrackFiles.AllColumns,
	).FROM(
		table.TrackFiles.INNER_JOIN(table.Tracks,
			table.TrackFiles.AudioHash.EQ(table.Tracks.AudioHash)),
	).WHERE(
		table.TrackFiles.AudioHash.IN(
			sqlite.SELECT(table.TrackFiles.AudioHash).
				FROM(table.TrackFiles).
				GROUP_BY(table.TrackFiles.AudioHash).
				HAVING(sqlite.COUNT(table.TrackFiles.ID).GT(sqlite.Int(1))),
		),
	).ORDER_BY(
		table.TrackFiles.AudioHash.ASC(),
		table.TrackFiles.FilePath.ASC(),
	)

	var results []struct {
		model.Tracks
		model.TrackFiles
	}
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &results)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get duplicates: %w", err)
	}

	groups := make(map[string]*track.DuplicateGroup)
	var order []string
	for _, r := range results {
		hash := derefStr(r.Tracks.AudioHash)
		g, ok := groups[hash]
		if !ok {
			g = &track.DuplicateGroup{AudioHash: hash}
			groups[hash] = g
			order = append(order, hash)
		}
		g.Files = append(g.Files, toTrackFileEntity(&r.TrackFiles))
	}

	result := make([]track.DuplicateGroup, len(order))
	for i, hash := range order {
		result[i] = *groups[hash]
	}
	return result, nil
}

func (r *TrackRepositoryImpl) DeleteByAudioHash(ctx context.Context, audioHash string) error {
	stmt := table.Tracks.DELETE().WHERE(
		table.Tracks.AudioHash.EQ(sqlite.String(audioHash)),
	)
	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("delete track: %w", err)
	}
	return nil
}

func (r *TrackRepositoryImpl) DeleteTrackFileByPath(ctx context.Context, filePath string) error {
	stmt := table.TrackFiles.DELETE().WHERE(
		table.TrackFiles.FilePath.EQ(sqlite.String(filePath)),
	)
	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("delete track file: %w", err)
	}
	return nil
}

func (r *TrackRepositoryImpl) UpdateTrack(ctx context.Context, u *track.TrackUpdate) error {
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	stmt := table.Tracks.UPDATE(
		table.Tracks.Rating,
		table.Tracks.Color,
		table.Tracks.Energy,
		table.Tracks.UpdatedAt,
	).SET(
		u.Rating,
		u.Color,
		u.Energy,
		now,
	).WHERE(
		table.Tracks.AudioHash.EQ(sqlite.String(u.AudioHash)),
	)

	_, err := stmt.ExecContext(ctx, r.db.TxOrDB(ctx))
	if err != nil {
		return fmt.Errorf("update track: %w", err)
	}
	return nil
}

func (r *TrackRepositoryImpl) FilterTracks(ctx context.Context, f *track.TrackFilter) (*track.TrackListResult, error) {
	join := table.TrackFiles.INNER_JOIN(table.Tracks,
		table.TrackFiles.AudioHash.EQ(table.Tracks.AudioHash))

	var conditions []sqlite.BoolExpression

	if f.Query != "" {
		pattern := "%" + f.Query + "%"
		conditions = append(conditions,
			table.TrackFiles.Title.LIKE(sqlite.String(pattern)).OR(
				table.TrackFiles.Artist.LIKE(sqlite.String(pattern))).OR(
				table.TrackFiles.Album.LIKE(sqlite.String(pattern))).OR(
				table.TrackFiles.FileName.LIKE(sqlite.String(pattern))),
		)
	}
	if f.BPMMin != nil {
		conditions = append(conditions, table.TrackFiles.Bpm.GT_EQ(sqlite.Float(float64(*f.BPMMin))))
	}
	if f.BPMMax != nil {
		conditions = append(conditions, table.TrackFiles.Bpm.LT_EQ(sqlite.Float(float64(*f.BPMMax))))
	}
	if len(f.Keys) > 0 {
		exprs := make([]sqlite.Expression, len(f.Keys))
		for i, k := range f.Keys {
			exprs[i] = sqlite.String(k)
		}
		conditions = append(conditions, table.TrackFiles.Key.IN(exprs...))
	}
	if len(f.Genres) > 0 {
		exprs := make([]sqlite.Expression, len(f.Genres))
		for i, g := range f.Genres {
			exprs[i] = sqlite.String(g)
		}
		conditions = append(conditions, table.TrackFiles.Genre.IN(exprs...))
	}
	if f.MinRating != nil {
		conditions = append(conditions, table.Tracks.Rating.GT_EQ(sqlite.Int32(*f.MinRating)))
	}

	var where sqlite.BoolExpression
	if len(conditions) > 0 {
		where = conditions[0]
		for _, c := range conditions[1:] {
			where = where.AND(c)
		}
	}

	// Count query
	countStmt := sqlite.SELECT(sqlite.COUNT(sqlite.STAR).AS("count")).FROM(join)
	if where != nil {
		countStmt = countStmt.WHERE(where)
	}

	var countResult struct{ Count int64 }
	err := countStmt.QueryContext(ctx, r.db.TxOrDB(ctx), &countResult)
	if err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, fmt.Errorf("filter tracks count: %w", err)
	}

	// Data query
	dataStmt := sqlite.SELECT(
		table.Tracks.AllColumns,
		table.TrackFiles.AllColumns,
	).FROM(join)
	if where != nil {
		dataStmt = dataStmt.WHERE(where)
	}

	orderCol := r.sortColumn(f.SortField)
	if f.SortAsc {
		dataStmt = dataStmt.ORDER_BY(orderCol.ASC())
	} else {
		dataStmt = dataStmt.ORDER_BY(orderCol.DESC())
	}

	limit := int64(f.Limit)
	if limit <= 0 {
		limit = 200
	}
	dataStmt = dataStmt.LIMIT(limit).OFFSET(int64(f.Offset))

	var results []struct {
		model.Tracks
		model.TrackFiles
	}
	err = dataStmt.QueryContext(ctx, r.db.TxOrDB(ctx), &results)
	if err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, fmt.Errorf("filter tracks: %w", err)
	}

	entities := make([]*track.TrackWithFile, len(results))
	for i, r := range results {
		entities[i] = toTrackWithFile(&r.Tracks, &r.TrackFiles)
	}

	return &track.TrackListResult{
		Tracks:     entities,
		TotalCount: countResult.Count,
	}, nil
}

func (r *TrackRepositoryImpl) sortColumn(field string) sqlite.Column {
	switch field {
	case "title":
		return table.TrackFiles.Title
	case "artist":
		return table.TrackFiles.Artist
	case "album":
		return table.TrackFiles.Album
	case "bpm":
		return table.TrackFiles.Bpm
	case "key":
		return table.TrackFiles.Key
	case "genre":
		return table.TrackFiles.Genre
	case "duration":
		return table.Tracks.DurationMs
	case "rating":
		return table.Tracks.Rating
	case "energy":
		return table.Tracks.Energy
	default:
		return table.TrackFiles.Artist
	}
}

func (r *TrackRepositoryImpl) DistinctKeys(ctx context.Context) ([]string, error) {
	stmt := sqlite.SELECT(table.TrackFiles.Key).
		FROM(table.TrackFiles).
		WHERE(table.TrackFiles.Key.IS_NOT_NULL()).
		GROUP_BY(table.TrackFiles.Key).
		ORDER_BY(table.TrackFiles.Key.ASC())

	var results []model.TrackFiles
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &results)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("distinct keys: %w", err)
	}

	keys := make([]string, 0, len(results))
	for _, r := range results {
		if r.Key != nil && *r.Key != "" {
			keys = append(keys, *r.Key)
		}
	}
	return keys, nil
}

func (r *TrackRepositoryImpl) DistinctGenres(ctx context.Context) ([]string, error) {
	stmt := sqlite.SELECT(table.TrackFiles.Genre).
		FROM(table.TrackFiles).
		WHERE(table.TrackFiles.Genre.IS_NOT_NULL()).
		GROUP_BY(table.TrackFiles.Genre).
		ORDER_BY(table.TrackFiles.Genre.ASC())

	var results []model.TrackFiles
	err := stmt.QueryContext(ctx, r.db.TxOrDB(ctx), &results)
	if err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("distinct genres: %w", err)
	}

	genres := make([]string, 0, len(results))
	for _, r := range results {
		if r.Genre != nil && *r.Genre != "" {
			genres = append(genres, *r.Genre)
		}
	}
	return genres, nil
}

// Conversion helpers

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func toTrackModel(t *track.Track) model.Tracks {
	return model.Tracks{
		AudioHash:  &t.AudioHash,
		DurationMs: t.DurationMs,
		Rating:     t.Rating,
		Color:      t.Color,
		Energy:     t.Energy,
	}
}

func toTrackEntity(m *model.Tracks) *track.Track {
	return &track.Track{
		AudioHash:  derefStr(m.AudioHash),
		DurationMs: m.DurationMs,
		Rating:     m.Rating,
		Color:      m.Color,
		Energy:     m.Energy,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

func toTrackFileModel(tf *track.TrackFile) model.TrackFiles {
	m := model.TrackFiles{
		AudioHash:      tf.AudioHash,
		FilePath:       tf.FilePath,
		FileName:       tf.FileName,
		FileSize:       tf.FileSize,
		FileModifiedAt: tf.FileModifiedAt,
		Title:          tf.Title,
		Artist:         tf.Artist,
		Album:          tf.Album,
		AlbumArtist:    tf.AlbumArtist,
		Genre:          tf.Genre,
		Year:           tf.Year,
		TrackNumber:    tf.TrackNumber,
		Key:            tf.Key,
		Bitrate:        tf.Bitrate,
		SampleRate:     tf.SampleRate,
		Channels:       tf.Channels,
		Comment:        tf.Comment,
		Label:          tf.Label,
		Remixer:        tf.Remixer,
		HasArtwork:     tf.HasArtwork,
	}
	if tf.BPM != nil {
		bpm32 := float32(*tf.BPM)
		m.Bpm = &bpm32
	}
	return m
}

func toTrackWithFile(t *model.Tracks, tf *model.TrackFiles) *track.TrackWithFile {
	twf := &track.TrackWithFile{
		AudioHash:      derefStr(t.AudioHash),
		DurationMs:     t.DurationMs,
		Rating:         t.Rating,
		Color:          t.Color,
		Energy:         t.Energy,
		TrackCreatedAt: t.CreatedAt,
		TrackUpdatedAt: t.UpdatedAt,
		FilePath:       tf.FilePath,
		FileName:       tf.FileName,
		FileSize:       tf.FileSize,
		FileModifiedAt: tf.FileModifiedAt,
		Title:          tf.Title,
		Artist:         tf.Artist,
		Album:          tf.Album,
		AlbumArtist:    tf.AlbumArtist,
		Genre:          tf.Genre,
		Year:           tf.Year,
		TrackNumber:    tf.TrackNumber,
		Key:            tf.Key,
		Bitrate:        tf.Bitrate,
		SampleRate:     tf.SampleRate,
		Channels:       tf.Channels,
		Comment:        tf.Comment,
		Label:          tf.Label,
		Remixer:        tf.Remixer,
		HasArtwork:     tf.HasArtwork,
		FileCreatedAt:  tf.CreatedAt,
	}
	if tf.ID != nil {
		twf.FileID = *tf.ID
	}
	if tf.Bpm != nil {
		bpm64 := float64(*tf.Bpm)
		twf.BPM = &bpm64
	}
	return twf
}

func toTrackFileEntity(m *model.TrackFiles) *track.TrackFile {
	tf := &track.TrackFile{
		AudioHash:      m.AudioHash,
		FilePath:       m.FilePath,
		FileName:       m.FileName,
		FileSize:       m.FileSize,
		FileModifiedAt: m.FileModifiedAt,
		Title:          m.Title,
		Artist:         m.Artist,
		Album:          m.Album,
		AlbumArtist:    m.AlbumArtist,
		Genre:          m.Genre,
		Year:           m.Year,
		TrackNumber:    m.TrackNumber,
		Key:            m.Key,
		Bitrate:        m.Bitrate,
		SampleRate:     m.SampleRate,
		Channels:       m.Channels,
		Comment:        m.Comment,
		Label:          m.Label,
		Remixer:        m.Remixer,
		HasArtwork:     m.HasArtwork,
		CreatedAt:      m.CreatedAt,
	}
	if m.ID != nil {
		tf.ID = *m.ID
	}
	if m.Bpm != nil {
		bpm64 := float64(*m.Bpm)
		tf.BPM = &bpm64
	}
	return tf
}
