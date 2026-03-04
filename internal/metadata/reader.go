package metadata

import (
	"fmt"
	"strconv"

	"go.senan.xyz/taglib"
)

type Metadata struct {
	Title       *string
	Artist      *string
	Album       *string
	AlbumArtist *string
	Genre       *string
	Year        *int32
	TrackNumber *int32
	BPM         *float64
	Key         *string
	Comment     *string
	Label       *string
	Remixer     *string
}

type Properties struct {
	DurationMs int32
	Bitrate    int32
	SampleRate int32
	Channels   int32
}

func Read(filePath string) (*Metadata, *Properties, error) {
	tags, err := taglib.ReadTags(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read tags: %w", err)
	}

	props, err := taglib.ReadProperties(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read properties: %w", err)
	}

	md := &Metadata{}
	md.Title = strPtrFromTag(tags, taglib.Title)
	md.Artist = strPtrFromTag(tags, taglib.Artist)
	md.Album = strPtrFromTag(tags, taglib.Album)
	md.AlbumArtist = strPtrFromTag(tags, taglib.AlbumArtist)
	md.Genre = strPtrFromTag(tags, taglib.Genre)
	md.Comment = strPtrFromTag(tags, taglib.Comment)
	md.Key = strPtrFromTag(tags, taglib.InitialKey, "KEY")
	md.Label = strPtrFromTag(tags, taglib.Label, "PUBLISHER")
	md.Remixer = strPtrFromTag(tags, "REMIXER", "MIXARTIST")

	if v, ok := intFromTags(tags, taglib.TrackNumber); ok {
		v32 := int32(v)
		md.TrackNumber = &v32
	}
	if v, ok := intFromTags(tags, taglib.Date); ok {
		v32 := int32(v)
		md.Year = &v32
	}
	if v, ok := floatFromTags(tags, taglib.BPM, "TBPM"); ok {
		md.BPM = &v
	}

	p := &Properties{
		DurationMs: int32(props.Length.Milliseconds()),
		Bitrate:    int32(props.Bitrate),
		SampleRate: int32(props.SampleRate),
		Channels:   int32(props.Channels),
	}

	return md, p, nil
}

func HasArtwork(filePath string) bool {
	img, err := taglib.ReadImage(filePath)
	if err != nil {
		return false
	}
	return len(img) > 0
}

func strPtrFromTag(tags map[string][]string, keys ...string) *string {
	for _, k := range keys {
		if vals, ok := tags[k]; ok && len(vals) > 0 && vals[0] != "" {
			return &vals[0]
		}
	}
	return nil
}

func intFromTags(tags map[string][]string, keys ...string) (int, bool) {
	for _, k := range keys {
		if vals, ok := tags[k]; ok && len(vals) > 0 {
			v, err := strconv.Atoi(vals[0])
			if err == nil {
				return v, true
			}
		}
	}
	return 0, false
}

func floatFromTags(tags map[string][]string, keys ...string) (float64, bool) {
	for _, k := range keys {
		if vals, ok := tags[k]; ok && len(vals) > 0 {
			v, err := strconv.ParseFloat(vals[0], 64)
			if err == nil {
				return v, true
			}
		}
	}
	return 0, false
}
