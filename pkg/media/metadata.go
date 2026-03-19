package media

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

// FileInfo contains metadata about a media file
type FileInfo struct {
	Path      string
	Name      string
	Size      int64
	ModTime   time.Time
	CreatedAt time.Time
}

// ExtractDate attempts to extract the creation date from a file
// Priority: EXIF DateTimeOriginal > File ModTime > Current Time
func ExtractDate(filePath string) (time.Time, error) {
	// Try EXIF first
	if date, err := extractEXIFDate(filePath); err == nil {
		return date, nil
	}

	// Fall back to file modification time
	info, err := os.Stat(filePath)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to stat file: %w", err)
	}

	return info.ModTime(), nil
}

// extractEXIFDate reads EXIF data and returns DateTimeOriginal
func extractEXIFDate(filePath string) (time.Time, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return time.Time{}, err
	}
	defer f.Close()

	x, err := exif.Decode(f)
	if err != nil {
		return time.Time{}, err
	}

	// Try DateTimeOriginal first (most accurate)
	tm, err := x.DateTime()
	if err != nil {
		return time.Time{}, err
	}

	return tm, nil
}

// GetFileInfo returns metadata for a file
func GetFileInfo(filePath string) (*FileInfo, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	createdAt, err := ExtractDate(filePath)
	if err != nil {
		// If we can't extract date, use mod time
		createdAt = info.ModTime()
	}

	return &FileInfo{
		Path:      filePath,
		Name:      filepath.Base(filePath),
		Size:      info.Size(),
		ModTime:   info.ModTime(),
		CreatedAt: createdAt,
	}, nil
}

// HasExtension checks if a file has one of the specified extensions (case-insensitive)
func HasExtension(filename string, extensions []string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	for _, validExt := range extensions {
		if strings.ToLower(validExt) == ext {
			return true
		}
	}
	return false
}
