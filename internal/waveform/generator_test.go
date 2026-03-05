package waveform_test

import (
	"os"
	"path/filepath"
	"testing"

	"kraito/internal/waveform"
)

func TestGenerate(t *testing.T) {
	testdataDir := filepath.Join("..", "..", "testdata")
	if _, err := os.Stat(testdataDir); os.IsNotExist(err) {
		t.Skip("testdata directory not found")
	}

	// Find an audio file in testdata
	entries, err := os.ReadDir(testdataDir)
	if err != nil {
		t.Fatal(err)
	}

	var audioFile string
	for _, e := range entries {
		if !e.IsDir() {
			ext := filepath.Ext(e.Name())
			switch ext {
			case ".mp3", ".flac", ".wav", ".aiff", ".m4a", ".ogg":
				audioFile = filepath.Join(testdataDir, e.Name())
			}
			if audioFile != "" {
				break
			}
		}
	}

	if audioFile == "" {
		t.Skip("no audio files found in testdata")
	}

	wf, err := waveform.Generate(audioFile)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if wf.SampleCount <= 0 {
		t.Error("expected positive sample count")
	}
	if len(wf.OverviewData) == 0 {
		t.Error("expected non-empty overview data")
	}
	if len(wf.OverviewData) != int(wf.SampleCount)*4 {
		t.Errorf("expected %d bytes (sampleCount*4), got %d", wf.SampleCount*4, len(wf.OverviewData))
	}

	t.Logf("Generated waveform: %d samples, %d bytes", wf.SampleCount, len(wf.OverviewData))
}
