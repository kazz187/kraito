package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

var supportedExtensions = map[string]bool{
	".mp3":  true,
	".flac": true,
	".wav":  true,
	".aiff": true,
	".aif":  true,
	".aifc": true,
	".m4a":  true,
	".m4p":  true,
	".mp4":  true,
	".ogg":  true,
	".opus": true,
	".wma":  true,
	".alac": true,
	".aac":  true,
}

type FileInfo struct {
	Path       string
	Name       string
	Size       int64
	ModifiedAt string
}

func ScanDirectory(dir string) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip inaccessible files
		}
		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !supportedExtensions[ext] {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		files = append(files, FileInfo{
			Path:       path,
			Name:       d.Name(),
			Size:       info.Size(),
			ModifiedAt: info.ModTime().UTC().Format("2006-01-02 15:04:05"),
		})

		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}
