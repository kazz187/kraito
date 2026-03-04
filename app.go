package main

import (
	"context"
	"log/slog"

	"kraito/internal/library"
	"kraito/internal/librarypath"
	"kraito/internal/track"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx         context.Context
	libService  *library.Service
	trackRepo   track.TrackRepository
	libPathRepo librarypath.LibraryPathRepository
}

func NewApp(libService *library.Service, trackRepo track.TrackRepository, libPathRepo librarypath.LibraryPathRepository) *App {
	return &App{
		libService:  libService,
		trackRepo:   trackRepo,
		libPathRepo: libPathRepo,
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
