package library

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"

	"kraito/internal/audiohash"
	"kraito/internal/librarypath"
	"kraito/internal/metadata"
	"kraito/internal/scanner"
	"kraito/internal/track"
	infradb "kraito/pkg/infrastructure/db"
	"kraito/pkg/infrastructure/jetdb"
)

type Service struct {
	db          *jetdb.Jet
	trackRepo   track.TrackRepository
	libPathRepo librarypath.LibraryPathRepository
}

func NewService(db *jetdb.Jet, trackRepo track.TrackRepository, libPathRepo librarypath.LibraryPathRepository) *Service {
	return &Service{
		db:          db,
		trackRepo:   trackRepo,
		libPathRepo: libPathRepo,
	}
}

type ScanProgress struct {
	Total     int    `json:"total"`
	Current   int    `json:"current"`
	FilePath  string `json:"filePath"`
	Error     string `json:"error,omitempty"`
}

func (s *Service) ScanLibrary(ctx context.Context, progressFn func(ScanProgress)) error {
	paths, err := s.libPathRepo.ListEnabled(ctx)
	if err != nil {
		return fmt.Errorf("list enabled library paths: %w", err)
	}

	var allFiles []scanner.FileInfo
	for _, lp := range paths {
		files, err := scanner.ScanDirectory(lp.Path)
		if err != nil {
			slog.WarnContext(ctx, "scan directory failed", "path", lp.Path, "error", err)
			continue
		}
		allFiles = append(allFiles, files...)
	}

	total := len(allFiles)
	for i, file := range allFiles {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		progress := ScanProgress{
			Total:    total,
			Current:  i + 1,
			FilePath: file.Path,
		}

		if err := s.processFile(ctx, file); err != nil {
			progress.Error = err.Error()
			slog.WarnContext(ctx, "process file failed", "path", file.Path, "error", err)
		}

		if progressFn != nil {
			progressFn(progress)
		}
	}

	return nil
}

func (s *Service) processFile(ctx context.Context, file scanner.FileInfo) error {
	return infradb.DoTransaction(ctx, s.db, func(ctx context.Context) error {
		hash, err := audiohash.Compute(file.Path)
		if err != nil {
			return fmt.Errorf("compute audio hash: %w", err)
		}

		md, props, err := metadata.Read(file.Path)
		if err != nil {
			slog.WarnContext(ctx, "read metadata failed, continuing with partial data", "path", file.Path, "error", err)
			md = &metadata.Metadata{}
			props = &metadata.Properties{}
		}

		t := &track.Track{
			AudioHash:  hash,
			DurationMs: &props.DurationMs,
		}
		if err := s.trackRepo.UpsertTrack(ctx, t); err != nil {
			return fmt.Errorf("upsert track: %w", err)
		}

		hasArt := int32(0)
		if metadata.HasArtwork(file.Path) {
			hasArt = 1
		}

		tf := &track.TrackFile{
			AudioHash:      hash,
			FilePath:       file.Path,
			FileName:       filepath.Base(file.Path),
			FileSize:       int32(file.Size),
			FileModifiedAt: file.ModifiedAt,
			Title:          md.Title,
			Artist:         md.Artist,
			Album:          md.Album,
			AlbumArtist:    md.AlbumArtist,
			Genre:          md.Genre,
			Year:           md.Year,
			TrackNumber:    md.TrackNumber,
			BPM:            md.BPM,
			Key:            md.Key,
			Bitrate:        &props.Bitrate,
			SampleRate:     &props.SampleRate,
			Channels:       &props.Channels,
			Comment:        md.Comment,
			Label:          md.Label,
			Remixer:        md.Remixer,
			HasArtwork:     hasArt,
		}
		if err := s.trackRepo.UpsertTrackFile(ctx, tf); err != nil {
			return fmt.Errorf("upsert track file: %w", err)
		}

		return nil
	})
}
