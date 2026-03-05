package repositoryimpl_test

import (
	"context"
	"path/filepath"
	"testing"

	"kraito/internal/track"
	trackimpl "kraito/internal/track/repositoryimpl"
	"kraito/pkg/infrastructure/jetdb"
)

func setupTestDB(t *testing.T) *jetdb.Jet {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := jetdb.NewJet(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := jetdb.Migrate(db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func seedTrack(t *testing.T, repo track.TrackRepository, ctx context.Context, hash string, bpm *float64, key *string, genre *string, rating int32) {
	t.Helper()
	dur := int32(180000)
	err := repo.UpsertTrack(ctx, &track.Track{
		AudioHash:  hash,
		DurationMs: &dur,
		Rating:     rating,
	})
	if err != nil {
		t.Fatal(err)
	}

	title := "Track " + hash[:8]
	artist := "Artist " + hash[:4]
	err = repo.UpsertTrackFile(ctx, &track.TrackFile{
		AudioHash:      hash,
		FilePath:       "/music/" + hash + ".mp3",
		FileName:       hash + ".mp3",
		FileSize:       1000000,
		FileModifiedAt: "2025-01-01 00:00:00",
		Title:          &title,
		Artist:         &artist,
		BPM:            bpm,
		Key:            key,
		Genre:          genre,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestFilterTracks(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	repo := trackimpl.NewTrackRepositoryImpl(db)

	bpm128 := 128.0
	bpm140 := 140.0
	keyAm := "Am"
	keyCm := "Cm"
	genreTechno := "Techno"
	genreHouse := "House"

	seedTrack(t, repo, ctx, "hash1111111111111111111111111111111111111111111111111111111111111111", &bpm128, &keyAm, &genreTechno, 3)
	seedTrack(t, repo, ctx, "hash2222222222222222222222222222222222222222222222222222222222222222", &bpm140, &keyCm, &genreHouse, 5)
	seedTrack(t, repo, ctx, "hash3333333333333333333333333333333333333333333333333333333333333333", nil, nil, nil, 0)

	// Test: no filters returns all
	result, err := repo.FilterTracks(ctx, &track.TrackFilter{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 3 {
		t.Errorf("expected 3 total, got %d", result.TotalCount)
	}

	// Test: BPM range filter
	bpmMin := 125.0
	bpmMax := 135.0
	result, err = repo.FilterTracks(ctx, &track.TrackFilter{
		BPMMin: &bpmMin,
		BPMMax: &bpmMax,
		Limit:  100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 1 {
		t.Errorf("expected 1 track with BPM 125-135, got %d", result.TotalCount)
	}

	// Test: key filter
	result, err = repo.FilterTracks(ctx, &track.TrackFilter{
		Keys:  []string{"Am"},
		Limit: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 1 {
		t.Errorf("expected 1 track with key Am, got %d", result.TotalCount)
	}

	// Test: genre filter
	result, err = repo.FilterTracks(ctx, &track.TrackFilter{
		Genres: []string{"Techno", "House"},
		Limit:  100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 2 {
		t.Errorf("expected 2 tracks with Techno or House, got %d", result.TotalCount)
	}

	// Test: min rating filter
	minRating := int32(4)
	result, err = repo.FilterTracks(ctx, &track.TrackFilter{
		MinRating: &minRating,
		Limit:     100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 1 {
		t.Errorf("expected 1 track with rating >= 4, got %d", result.TotalCount)
	}

	// Test: query search
	result, err = repo.FilterTracks(ctx, &track.TrackFilter{
		Query: "hash1111",
		Limit: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalCount != 1 {
		t.Errorf("expected 1 track matching query, got %d", result.TotalCount)
	}

	// Test: sort by BPM desc
	result, err = repo.FilterTracks(ctx, &track.TrackFilter{
		SortField: "bpm",
		SortAsc:   false,
		Limit:     100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Tracks) > 0 && result.Tracks[0].BPM != nil && *result.Tracks[0].BPM != 140.0 {
		t.Errorf("expected first track BPM 140, got %v", result.Tracks[0].BPM)
	}
}

func TestUpdateTrack(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	repo := trackimpl.NewTrackRepositoryImpl(db)

	hash := "hashupdate111111111111111111111111111111111111111111111111111111111"
	seedTrack(t, repo, ctx, hash, nil, nil, nil, 0)

	// Update rating, color, energy
	err := repo.UpdateTrack(ctx, &track.TrackUpdate{
		AudioHash: hash,
		Rating:    4,
		Color:     "#ef4444",
		Energy:    7,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify update
	tr, err := repo.FindByAudioHash(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Rating != 4 {
		t.Errorf("expected rating 4, got %d", tr.Rating)
	}
	if tr.Color != "#ef4444" {
		t.Errorf("expected color #ef4444, got %s", tr.Color)
	}
	if tr.Energy != 7 {
		t.Errorf("expected energy 7, got %d", tr.Energy)
	}
}

func TestDistinctKeysAndGenres(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	repo := trackimpl.NewTrackRepositoryImpl(db)

	keyAm := "Am"
	keyCm := "Cm"
	genreTechno := "Techno"
	genreHouse := "House"

	seedTrack(t, repo, ctx, "hashkey1111111111111111111111111111111111111111111111111111111111111", nil, &keyAm, &genreTechno, 0)
	seedTrack(t, repo, ctx, "hashkey2222222222222222222222222222222222222222222222222222222222222", nil, &keyCm, &genreHouse, 0)
	seedTrack(t, repo, ctx, "hashkey3333333333333333333333333333333333333333333333333333333333333", nil, &keyAm, &genreTechno, 0)

	keys, err := repo.DistinctKeys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Errorf("expected 2 distinct keys, got %d: %v", len(keys), keys)
	}

	genres, err := repo.DistinctGenres(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(genres) != 2 {
		t.Errorf("expected 2 distinct genres, got %d: %v", len(genres), genres)
	}
}
