package waveform

import (
	"encoding/binary"
	"fmt"
	"math"
	"os/exec"
)

const (
	overviewSamples = 1800
	sampleRate      = 22050
)

// Generate decodes audio to mono 22050Hz PCM and downsamples to 1800 min/max pairs.
func Generate(filePath string) (*Waveform, error) {
	cmd := exec.Command("ffmpeg",
		"-i", filePath,
		"-f", "s16le",
		"-ac", "1",
		"-ar", fmt.Sprintf("%d", sampleRate),
		"-v", "quiet",
		"-",
	)

	pcm, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg decode %q: %w", filePath, err)
	}
	if len(pcm) == 0 {
		return nil, fmt.Errorf("ffmpeg produced no output for %q", filePath)
	}

	totalSamples := len(pcm) / 2
	samplesPerBin := totalSamples / overviewSamples
	if samplesPerBin < 1 {
		samplesPerBin = 1
	}

	bins := overviewSamples
	if totalSamples < overviewSamples {
		bins = totalSamples
	}

	// Each bin produces a min/max int16 pair = 4 bytes
	overview := make([]byte, bins*4)

	for i := 0; i < bins; i++ {
		start := i * samplesPerBin
		end := start + samplesPerBin
		if end > totalSamples {
			end = totalSamples
		}

		minVal := int16(math.MaxInt16)
		maxVal := int16(math.MinInt16)

		for j := start; j < end; j++ {
			sample := int16(binary.LittleEndian.Uint16(pcm[j*2 : j*2+2]))
			if sample < minVal {
				minVal = sample
			}
			if sample > maxVal {
				maxVal = sample
			}
		}

		binary.LittleEndian.PutUint16(overview[i*4:], uint16(minVal))
		binary.LittleEndian.PutUint16(overview[i*4+2:], uint16(maxVal))
	}

	return &Waveform{
		OverviewData: overview,
		SampleCount:  int32(bins),
	}, nil
}
