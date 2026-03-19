package copier

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/schollz/progressbar/v3"
	"github.com/tylervollick/stash/pkg/media"
)

// Copier handles file copying operations
type Copier struct {
	PreserveTimestamps bool
	VerifyChecksum     bool
}

// CopyResult contains the result of a copy operation
type CopyResult struct {
	SourcePath string
	DestPath   string
	BytesCopied int64
	Verified   bool
	Error      error
}

// NewCopier creates a new file copier
func NewCopier(preserveTimestamps, verifyChecksum bool) *Copier {
	return &Copier{
		PreserveTimestamps: preserveTimestamps,
		VerifyChecksum:     verifyChecksum,
	}
}

// CopyFile copies a single file from source to destination with progress bar
func (c *Copier) CopyFile(fileInfo *media.FileInfo, destPath string) (*CopyResult, error) {
	result := &CopyResult{
		SourcePath: fileInfo.Path,
		DestPath:   destPath,
	}

	// Create destination directory if it doesn't exist
	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		result.Error = fmt.Errorf("failed to create directory: %w", err)
		return result, result.Error
	}

	// Open source file
	src, err := os.Open(fileInfo.Path)
	if err != nil {
		result.Error = fmt.Errorf("failed to open source: %w", err)
		return result, result.Error
	}
	defer src.Close()

	// Create destination file
	dst, err := os.Create(destPath)
	if err != nil {
		result.Error = fmt.Errorf("failed to create destination: %w", err)
		return result, result.Error
	}
	defer dst.Close()

	// Create progress bar
	bar := progressbar.DefaultBytes(
		fileInfo.Size,
		filepath.Base(fileInfo.Path),
	)

	// Copy with progress
	written, err := io.Copy(io.MultiWriter(dst, bar), src)
	if err != nil {
		result.Error = fmt.Errorf("failed to copy: %w", err)
		return result, result.Error
	}

	result.BytesCopied = written

	// Sync to ensure data is written
	if err := dst.Sync(); err != nil {
		result.Error = fmt.Errorf("failed to sync: %w", err)
		return result, result.Error
	}

	// Preserve timestamps if requested
	if c.PreserveTimestamps {
		if err := os.Chtimes(destPath, fileInfo.ModTime, fileInfo.ModTime); err != nil {
			// Log warning but don't fail
			fmt.Fprintf(os.Stderr, "Warning: failed to preserve timestamps: %v\n", err)
		}
	}

	// Verify checksum if requested
	if c.VerifyChecksum {
		fmt.Println("\nVerifying checksum...")
		if err := c.verifyChecksum(fileInfo.Path, destPath); err != nil {
			result.Error = fmt.Errorf("checksum verification failed: %w", err)
			// Delete the corrupted file
			os.Remove(destPath)
			return result, result.Error
		}
		result.Verified = true
	}

	return result, nil
}

// CopyFiles copies multiple files with overall progress
func (c *Copier) CopyFiles(files []*media.FileInfo, destPaths []string, showProgress bool) ([]*CopyResult, error) {
	if len(files) != len(destPaths) {
		return nil, fmt.Errorf("files and destPaths must have same length")
	}

	results := make([]*CopyResult, len(files))
	
	for i, fileInfo := range files {
		if showProgress {
			fmt.Printf("\n[%d/%d] Copying: %s\n", i+1, len(files), filepath.Base(fileInfo.Path))
		}

		result, err := c.CopyFile(fileInfo, destPaths[i])
		results[i] = result

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error copying %s: %v\n", fileInfo.Path, err)
			// Continue with next file
			continue
		}
	}

	return results, nil
}

// verifyChecksum compares SHA-256 checksums of source and destination files
func (c *Copier) verifyChecksum(srcPath, dstPath string) error {
	srcChecksum, err := calculateChecksum(srcPath)
	if err != nil {
		return fmt.Errorf("failed to calculate source checksum: %w", err)
	}

	dstChecksum, err := calculateChecksum(dstPath)
	if err != nil {
		return fmt.Errorf("failed to calculate destination checksum: %w", err)
	}

	if srcChecksum != dstChecksum {
		return fmt.Errorf("checksums do not match (src: %s, dst: %s)", srcChecksum, dstChecksum)
	}

	return nil
}

// calculateChecksum calculates SHA-256 checksum of a file
func calculateChecksum(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
