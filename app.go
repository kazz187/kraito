package main

import (
	"context"
	"log/slog"

	"kraito/internal/library"
	"kraito/internal/librarypath"
	"kraito/internal/track"
	"kraito/internal/waveform"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx          context.Context
	libService   *library.Service
	trackRepo    track.TrackRepository
	libPathRepo  librarypath.LibraryPathRepository
	waveformRepo waveform.WaveformRepository
}

func NewApp(libService *library.Service, trackRepo track.TrackRepository, libPathRepo librarypath.LibraryPathRepository, waveformRepo waveform.WaveformRepository) *App {
	return &App{
		libService:   libService,
		trackRepo:    trackRepo,
		libPathRepo:  libPathRepo,
		waveformRepo: waveformRepo,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// AddLibraryPath adds a directory path to the library
func (a *App) AddLibraryPath(path string) error {
	return a.libPathRepo.Create(a.ctx, path)
}

// RemoveLibraryPath removes a library path by ID
func (a *App) RemoveLibraryPath(id int32) error {
	return a.libPathRepo.Delete(a.ctx, id)
}

// GetLibraryPaths returns all library paths
func (a *App) GetLibraryPaths() ([]*librarypath.LibraryPath, error) {
	return a.libPathRepo.List(a.ctx)
}

// SelectDirectory opens a native directory picker dialog
func (a *App) SelectDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Music Library Folder",
	})
}

// ScanLibrary scans all enabled library paths and imports tracks
func (a *App) ScanLibrary() error {
	go func() {
		err := a.libService.ScanLibrary(a.ctx, func(progress library.ScanProgress) {
			runtime.EventsEmit(a.ctx, "scan:progress", progress)
		})
		if err != nil {
			slog.Error("scan library failed", "error", err)
			runtime.EventsEmit(a.ctx, "scan:error", err.Error())
			return
		}
		runtime.EventsEmit(a.ctx, "scan:complete", nil)
	}()
	return nil
}

// GetTracks returns a paginated list of tracks
func (a *App) GetTracks(offset, limit int32) ([]*track.TrackWithFile, error) {
	return a.trackRepo.List(a.ctx, offset, limit)
}

// SearchTracks searches tracks by query string
func (a *App) SearchTracks(query string, offset, limit int32) ([]*track.TrackWithFile, error) {
	return a.trackRepo.Search(a.ctx, query, offset, limit)
}

// GetDuplicates returns groups of duplicate tracks
func (a *App) GetDuplicates() ([]track.DuplicateGroup, error) {
	return a.trackRepo.GetDuplicates(a.ctx)
}

// DeleteTrack removes a track and all its files by audio hash
func (a *App) DeleteTrack(audioHash string) error {
	return a.trackRepo.DeleteByAudioHash(a.ctx, audioHash)
}

// DeleteTrackFile removes a single track file by path
func (a *App) DeleteTrackFile(filePath string) error {
	return a.trackRepo.DeleteTrackFileByPath(a.ctx, filePath)
}

// UpdateTrack updates rating, color, and energy for a track
func (a *App) UpdateTrack(u track.TrackUpdate) error {
	return a.trackRepo.UpdateTrack(a.ctx, &u)
}

// FilterTracks returns filtered and sorted tracks with total count
func (a *App) FilterTracks(f track.TrackFilter) (*track.TrackListResult, error) {
	return a.trackRepo.FilterTracks(a.ctx, &f)
}

// GetDistinctKeys returns all unique key values from track files
func (a *App) GetDistinctKeys() ([]string, error) {
	return a.trackRepo.DistinctKeys(a.ctx)
}

// GetDistinctGenres returns all unique genre values from track files
func (a *App) GetDistinctGenres() ([]string, error) {
	return a.trackRepo.DistinctGenres(a.ctx)
}

// GetWaveform returns waveform data for a track
func (a *App) GetWaveform(audioHash string) (*waveform.WaveformResponse, error) {
	w, err := a.waveformRepo.FindByAudioHash(a.ctx, audioHash)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, nil
	}
	return &waveform.WaveformResponse{
		AudioHash:    w.AudioHash,
		OverviewData: w.OverviewData,
		SampleCount:  w.SampleCount,
	}, nil
}

// RescanTrack re-reads metadata for a single track file
func (a *App) RescanTrack(filePath string) error {
	return a.libService.RescanFile(a.ctx, filePath)
}

// GenerateWaveforms generates waveform data for all tracks asynchronously
func (a *App) GenerateWaveforms() error {
	go func() {
		err := a.libService.GenerateWaveforms(a.ctx, func(progress library.WaveformProgress) {
			runtime.EventsEmit(a.ctx, "waveform:progress", progress)
		})
		if err != nil {
			slog.Error("generate waveforms failed", "error", err)
			runtime.EventsEmit(a.ctx, "waveform:error", err.Error())
			return
		}
		runtime.EventsEmit(a.ctx, "waveform:complete", nil)
	}()
	return nil
}
