package library_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"kraito/internal/library"
	libpathimpl "kraito/internal/librarypath/repositoryimpl"
	trackimpl "kraito/internal/track/repositoryimpl"
	waveformimpl "kraito/internal/waveform/repositoryimpl"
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

func TestScanLibrary(t *testing.T) {
	testdataDir := filepath.Join("..", "..", "testdata")
	if _, err := os.Stat(testdataDir); os.IsNotExist(err) {
		t.Skip("testdata directory not found")
	}

	db := setupTestDB(t)
	ctx := context.Background()

	trackRepo := trackimpl.NewTrackRepositoryImpl(db)
	libPathRepo := libpathimpl.NewLibraryPathRepositoryImpl(db)
	waveformRepo := waveformimpl.NewWaveformRepositoryImpl(db)
	svc := library.NewService(db, trackRepo, libPathRepo, waveformRepo)

	absTestdata, _ := filepath.Abs(testdataDir)
	if err := libPathRepo.Create(ctx, absTestdata); err != nil {
		t.Fatalf("create library path: %v", err)
	}

	paths, err := libPathRepo.ListEnabled(ctx)
	if err != nil {
		t.Fatalf("list enabled: %v", err)
	}
	if len(paths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(paths))
	}

	var progressCount int
	err = svc.ScanLibrary(ctx, func(p library.ScanProgress) {
		progressCount++
		t.Logf("Progress: %d/%d %s", p.Current, p.Total, filepath.Base(p.FilePath))
		if p.Error != "" {
			t.Logf("  Error: %s", p.Error)
		}
	})
	if err != nil {
		t.Fatalf("scan library: %v", err)
	}

	if progressCount == 0 {
		t.Fatal("expected progress callbacks but got none")
	}

	tracks, err := trackRepo.List(ctx, 0, 100)
	if err != nil {
		t.Fatalf("list tracks: %v", err)
	}

	t.Logf("Scanned %d files, got %d track results", progressCount, len(tracks))

	for _, tw := range tracks {
		t.Logf("  Track: %s | Artist: %s | BPM: %v | Key: %v",
			ptrOr(tw.Title, tw.FileName),
			ptrOr(tw.Artist, "-"),
			fmtBPM(tw.BPM),
			ptrOr(tw.Key, "-"),
		)
	}

	if len(tracks) == 0 {
		t.Error("expected at least one track after scanning testdata")
	}
}

func ptrOr(s *string, def string) string {
	if s != nil {
		return *s
	}
	return def
}

func fmtBPM(bpm *float64) string {
	if bpm != nil {
		return fmt.Sprintf("%.1f", *bpm)
	}
	return "-"
}
