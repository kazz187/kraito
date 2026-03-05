package library

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"kraito/internal/audiohash"
	"kraito/internal/librarypath"
	"kraito/internal/metadata"
	"kraito/internal/scanner"
	"kraito/internal/track"
	"kraito/internal/waveform"
	infradb "kraito/pkg/infrastructure/db"
	"kraito/pkg/infrastructure/jetdb"
)

type Service struct {
	db           *jetdb.Jet
	trackRepo    track.TrackRepository
	libPathRepo  librarypath.LibraryPathRepository
	waveformRepo waveform.WaveformRepository
}

func NewService(db *jetdb.Jet, trackRepo track.TrackRepository, libPathRepo librarypath.LibraryPathRepository, waveformRepo waveform.WaveformRepository) *Service {
	return &Service{
		db:           db,
		trackRepo:    trackRepo,
		libPathRepo:  libPathRepo,
		waveformRepo: waveformRepo,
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

type WaveformProgress struct {
	Total   int    `json:"total"`
	Current int    `json:"current"`
	Error   string `json:"error,omitempty"`
}

func (s *Service) GenerateWaveforms(ctx context.Context, progressFn func(WaveformProgress)) error {
	// Get all tracks that don't have waveforms yet
	result, err := s.trackRepo.FilterTracks(ctx, &track.TrackFilter{Limit: 10000})
	if err != nil {
		return fmt.Errorf("list tracks for waveforms: %w", err)
	}

	total := len(result.Tracks)
	for i, t := range result.Tracks {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		progress := WaveformProgress{
			Total:   total,
			Current: i + 1,
		}

		exists, err := s.waveformRepo.Exists(ctx, t.AudioHash)
		if err != nil {
			progress.Error = err.Error()
			slog.WarnContext(ctx, "check waveform exists failed", "audioHash", t.AudioHash, "error", err)
			if progressFn != nil {
				progressFn(progress)
			}
			continue
		}
		if exists {
			if progressFn != nil {
				progressFn(progress)
			}
			continue
		}

		wf, err := waveform.Generate(t.FilePath)
		if err != nil {
			progress.Error = err.Error()
			slog.WarnContext(ctx, "generate waveform failed", "path", t.FilePath, "error", err)
			if progressFn != nil {
				progressFn(progress)
			}
			continue
		}

		wf.AudioHash = t.AudioHash
		if err := s.waveformRepo.Upsert(ctx, wf); err != nil {
			progress.Error = err.Error()
			slog.WarnContext(ctx, "save waveform failed", "audioHash", t.AudioHash, "error", err)
		}

		if progressFn != nil {
			progressFn(progress)
		}
	}

	return nil
}

func (s *Service) RescanFile(ctx context.Context, filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("stat file: %w", err)
	}
	file := scanner.FileInfo{
		Path:       filePath,
		Name:       filepath.Base(filePath),
		Size:       info.Size(),
		ModifiedAt: info.ModTime().UTC().Format("2006-01-02 15:04:05"),
	}
	return s.processFile(ctx, file)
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
