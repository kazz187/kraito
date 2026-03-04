package audiohash

import (
	"crypto/sha256"
	"fmt"
	"os/exec"
)

// pcmBytesFor30s is the number of bytes for 30 seconds of mono 16-bit 22050Hz PCM.
// 22050 samples/sec * 2 bytes/sample * 30 sec = 1,323,000 bytes
const pcmBytesFor30s = 22050 * 2 * 30

// Compute returns the SHA-256 hash of the first 30 seconds of audio,
// decoded to mono 22050Hz 16-bit PCM via FFmpeg.
func Compute(filePath string) (string, error) {
	cmd := exec.Command("ffmpeg",
		"-i", filePath,
		"-f", "s16le",
		"-ac", "1",
		"-ar", "22050",
		"-t", "30",
		"-v", "quiet",
		"-",
	)

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("ffmpeg decode %q: %w", filePath, err)
	}
	if len(out) == 0 {
		return "", fmt.Errorf("ffmpeg produced no output for %q", filePath)
	}

	// Use up to 30 seconds of PCM data
	data := out
	if len(data) > pcmBytesFor30s {
		data = data[:pcmBytesFor30s]
	}

	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash), nil
}
