package track

import "context"

type TrackRepository interface {
	UpsertTrack(ctx context.Context, t *Track) error
	UpsertTrackFile(ctx context.Context, tf *TrackFile) error
	FindByAudioHash(ctx context.Context, audioHash string) (*Track, error)
	Search(ctx context.Context, query string, offset, limit int32) ([]*TrackWithFile, error)
	List(ctx context.Context, offset, limit int32) ([]*TrackWithFile, error)
	GetDuplicates(ctx context.Context) ([]DuplicateGroup, error)
	DeleteByAudioHash(ctx context.Context, audioHash string) error
	DeleteTrackFileByPath(ctx context.Context, filePath string) error
	UpdateTrack(ctx context.Context, u *TrackUpdate) error
	FilterTracks(ctx context.Context, f *TrackFilter) (*TrackListResult, error)
	DistinctKeys(ctx context.Context) ([]string, error)
	DistinctGenres(ctx context.Context) ([]string, error)
}
