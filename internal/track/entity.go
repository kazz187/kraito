package track

type Track struct {
	AudioHash  string
	DurationMs *int32
	Rating     int32
	Color      string
	Energy     int32
	CreatedAt  string
	UpdatedAt  string
}

type TrackFile struct {
	ID             int32
	AudioHash      string
	FilePath       string
	FileName       string
	FileSize       int32
	FileModifiedAt string
	Title          *string
	Artist         *string
	Album          *string
	AlbumArtist    *string
	Genre          *string
	Year           *int32
	TrackNumber    *int32
	BPM            *float64
	Key            *string
	Bitrate        *int32
	SampleRate     *int32
	Channels       *int32
	Comment        *string
	Label          *string
	Remixer        *string
	HasArtwork     int32
	CreatedAt      string
}

type TrackWithFile struct {
	Track
	TrackFile
}

type DuplicateGroup struct {
	AudioHash string
	Files     []*TrackFile
}
