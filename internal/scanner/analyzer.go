package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tylervollick/stash/pkg/media"
)

// MisplacedFile represents a file that's in the wrong folder
type MisplacedFile struct {
	CurrentPath  string
	ExpectedPath string
	FileInfo     *media.FileInfo
}

// Analyzer analyzes files for misplacement
type Analyzer struct {
	FolderStructure string
	Extensions      []string
}

// NewAnalyzer creates a new analyzer
func NewAnalyzer(folderStructure string, extensions []string) *Analyzer {
	return &Analyzer{
		FolderStructure: folderStructure,
		Extensions:      extensions,
	}
}

// FindMisplacedFiles scans a directory and finds files in wrong date folders
func (a *Analyzer) FindMisplacedFiles(rootPath string) ([]*MisplacedFile, error) {
	var misplaced []*MisplacedFile

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			return nil
		}

		// Only check files with matching extensions
		if !media.HasExtension(info.Name(), a.Extensions) {
			return nil
		}

		// Get file metadata
		fileInfo, err := media.GetFileInfo(path)
		if err != nil {
			return nil
		}

		// Calculate expected path
		expectedDir := media.GeneratePath(rootPath, fileInfo.CreatedAt, a.FolderStructure, "")
		expectedPath := filepath.Join(expectedDir, fileInfo.Name)

		// Normalize paths for comparison
		currentDir := filepath.Dir(path)
		
		// Extract just the date portion (remove event folders)
		currentDateDir := a.extractDateFolder(currentDir, rootPath)
		expectedDateDir := a.extractDateFolder(expectedDir, rootPath)

		// Check if file is misplaced
		if currentDateDir != expectedDateDir {
			misplaced = append(misplaced, &MisplacedFile{
				CurrentPath:  path,
				ExpectedPath: expectedPath,
				FileInfo:     fileInfo,
			})
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan for misplaced files: %w", err)
	}

	return misplaced, nil
}

// extractDateFolder extracts the date portion of a path, ignoring event folders
func (a *Analyzer) extractDateFolder(fullPath, rootPath string) string {
	// Get relative path from root
	relPath, err := filepath.Rel(rootPath, fullPath)
	if err != nil {
		return fullPath
	}

	parts := strings.Split(relPath, string(filepath.Separator))
	
	// For YYYY_MM or YYYY_MM_DD, the date folder is the first part
	if a.FolderStructure == "YYYY_MM" || a.FolderStructure == "YYYY_MM_DD" {
		if len(parts) > 0 {
			return parts[0]
		}
	}
	
	// For YYYY/MM or YYYY/MM/DD, the date folders are the first 2 or 3 parts
	if a.FolderStructure == "YYYY/MM" {
		if len(parts) >= 2 {
			return filepath.Join(parts[0], parts[1])
		}
	}
	
	if a.FolderStructure == "YYYY/MM/DD" {
		if len(parts) >= 3 {
			return filepath.Join(parts[0], parts[1], parts[2])
		}
	}

	return relPath
}
