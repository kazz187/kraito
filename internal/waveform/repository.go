package waveform

import "context"

type WaveformRepository interface {
	Upsert(ctx context.Context, w *Waveform) error
	FindByAudioHash(ctx context.Context, audioHash string) (*Waveform, error)
	Exists(ctx context.Context, audioHash string) (bool, error)
}
