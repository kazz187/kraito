package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"kraito/internal/library"
	libpathimpl "kraito/internal/librarypath/repositoryimpl"
	trackimpl "kraito/internal/track/repositoryimpl"
	waveformimpl "kraito/internal/waveform/repositoryimpl"
	"kraito/pkg/infrastructure/jetdb"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dbPath := defaultDBPath()

	db, err := jetdb.NewJet(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := migrate(db); err != nil {
		log.Fatalf("Failed to apply schema: %v", err)
	}

	trackRepo := trackimpl.NewTrackRepositoryImpl(db)
	libPathRepo := libpathimpl.NewLibraryPathRepositoryImpl(db)
	waveformRepo := waveformimpl.NewWaveformRepositoryImpl(db)
	libService := library.NewService(db, trackRepo, libPathRepo, waveformRepo)

	app := NewApp(libService, trackRepo, libPathRepo, waveformRepo)

	if err := wails.Run(&options.App{
		Title:  "Kraito",
		Width:  1280,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	}); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func defaultDBPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "kraito.db"
	}
	return filepath.Join(home, ".kraito", "kraito.db")
}
