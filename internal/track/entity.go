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
	AudioHash      string   `json:"audioHash"`
	DurationMs     *int32   `json:"durationMs"`
	Rating         int32    `json:"rating"`
	Color          string   `json:"color"`
	Energy         int32    `json:"energy"`
	TrackCreatedAt string   `json:"trackCreatedAt"`
	TrackUpdatedAt string   `json:"trackUpdatedAt"`
	FileID         int32    `json:"fileId"`
	FilePath       string   `json:"filePath"`
	FileName       string   `json:"fileName"`
	FileSize       int32    `json:"fileSize"`
	FileModifiedAt string   `json:"fileModifiedAt"`
	Title          *string  `json:"title"`
	Artist         *string  `json:"artist"`
	Album          *string  `json:"album"`
	AlbumArtist    *string  `json:"albumArtist"`
	Genre          *string  `json:"genre"`
	Year           *int32   `json:"year"`
	TrackNumber    *int32   `json:"trackNumber"`
	BPM            *float64 `json:"bpm"`
	Key            *string  `json:"key"`
	Bitrate        *int32   `json:"bitrate"`
	SampleRate     *int32   `json:"sampleRate"`
	Channels       *int32   `json:"channels"`
	Comment        *string  `json:"comment"`
	Label          *string  `json:"label"`
	Remixer        *string  `json:"remixer"`
	HasArtwork     int32    `json:"hasArtwork"`
	FileCreatedAt  string   `json:"fileCreatedAt"`
}

type DuplicateGroup struct {
	AudioHash string
	Files     []*TrackFile
}
