package scanner

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tylervollick/stash/pkg/media"
)

// FileIndex is an in-memory index of files for fast duplicate detection
type FileIndex struct {
	// Map of basename -> list of sizes
	index map[string][]int64
	// Map of basename+size -> full path
	paths map[string]string
}

// NewFileIndex creates a new file index
func NewFileIndex() *FileIndex {
	return &FileIndex{
		index: make(map[string][]int64),
		paths: make(map[string]string),
	}
}

// BuildIndex scans a directory and builds an index of all files
func (fi *FileIndex) BuildIndex(rootPath string, extensions []string) error {
	return filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip inaccessible files
		}

		if info.IsDir() {
			return nil
		}

		// Only index files with matching extensions (if specified)
		if len(extensions) > 0 && !media.HasExtension(info.Name(), extensions) {
			return nil
		}

		basename := filepath.Base(path)
		size := info.Size()

		// Add to index
		fi.index[basename] = append(fi.index[basename], size)
		
		// Store the full path
		key := fi.makeKey(basename, size)
		fi.paths[key] = path

		return nil
	})
}

// Exists checks if a file with the same name and size exists in the index
func (fi *FileIndex) Exists(fileInfo *media.FileInfo) (bool, string) {
	basename := filepath.Base(fileInfo.Path)
	sizes, exists := fi.index[basename]
	
	if !exists {
		return false, ""
	}

	// Check if any of the sizes match
	for _, size := range sizes {
		if size == fileInfo.Size {
			key := fi.makeKey(basename, size)
			if path, ok := fi.paths[key]; ok {
				return true, path
			}
		}
	}

	return false, ""
}

// makeKey creates a unique key from basename and size
func (fi *FileIndex) makeKey(basename string, size int64) string {
	return strings.ToLower(basename) + ":" + filepath.Base(filepath.Base(basename))
}

// Count returns the total number of files in the index
func (fi *FileIndex) Count() int {
	return len(fi.paths)
}
