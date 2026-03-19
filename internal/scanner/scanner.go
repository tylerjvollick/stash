package scanner

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tylervollick/stash/pkg/media"
)

// Scanner scans directories for media files
type Scanner struct {
	Extensions []string
}

// ScanResult contains the results of a scan
type ScanResult struct {
	Files []*media.FileInfo
	Total int
	Size  int64
}

// NewScanner creates a new scanner with the given extensions
func NewScanner(extensions []string) *Scanner {
	return &Scanner{
		Extensions: extensions,
	}
}

// Scan walks a directory and finds all matching media files
func (s *Scanner) Scan(rootPath string, progress func(int)) (*ScanResult, error) {
	var files []*media.FileInfo
	total := 0

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Skip files/directories we can't access
			return nil
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		total++
		if progress != nil {
			progress(total)
		}

		// Check if file has a matching extension
		if !media.HasExtension(info.Name(), s.Extensions) {
			return nil
		}

		// Get file metadata
		fileInfo, err := media.GetFileInfo(path)
		if err != nil {
			// Log error but continue scanning
			fmt.Fprintf(os.Stderr, "Warning: failed to get info for %s: %v\n", path, err)
			return nil
		}

		files = append(files, fileInfo)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan directory: %w", err)
	}

	// Calculate total size
	var totalSize int64
	for _, f := range files {
		totalSize += f.Size
	}

	return &ScanResult{
		Files: files,
		Total: total,
		Size:  totalSize,
	}, nil
}
