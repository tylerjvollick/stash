package media

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// GeneratePath creates a path based on the folder structure pattern and date
func GeneratePath(baseDir string, date time.Time, pattern string, eventName string) string {
	var folderPath string

	switch pattern {
	case "YYYY_MM":
		folderPath = date.Format("2006_01")
	case "YYYY/MM":
		folderPath = filepath.Join(date.Format("2006"), date.Format("01"))
	case "YYYY_MM_DD":
		folderPath = date.Format("2006_01_02")
	case "YYYY/MM/DD":
		folderPath = filepath.Join(date.Format("2006"), date.Format("01"), date.Format("02"))
	default:
		// Default to YYYY_MM if unknown pattern
		folderPath = date.Format("2006_01")
	}

	path := filepath.Join(baseDir, folderPath)

	// Add event folder if specified
	if eventName != "" {
		// Sanitize event name
		eventName = sanitizeFolderName(eventName)
		path = filepath.Join(path, eventName)
	}

	return path
}

// ParseFolderDate attempts to extract a date from a folder path
func ParseFolderDate(folderPath string, pattern string) (time.Time, error) {
	// Get the last component of the path (the folder name)
	folderName := filepath.Base(folderPath)

	var layout string
	var dateStr string

	switch pattern {
	case "YYYY_MM":
		layout = "2006_01"
		dateStr = folderName
	case "YYYY/MM":
		// For nested paths, we need to get the year and month
		parts := strings.Split(folderPath, string(filepath.Separator))
		if len(parts) < 2 {
			return time.Time{}, fmt.Errorf("invalid path for YYYY/MM pattern")
		}
		year := parts[len(parts)-2]
		month := parts[len(parts)-1]
		layout = "2006_01"
		dateStr = year + "_" + month
	case "YYYY_MM_DD":
		layout = "2006_01_02"
		dateStr = folderName
	case "YYYY/MM/DD":
		parts := strings.Split(folderPath, string(filepath.Separator))
		if len(parts) < 3 {
			return time.Time{}, fmt.Errorf("invalid path for YYYY/MM/DD pattern")
		}
		year := parts[len(parts)-3]
		month := parts[len(parts)-2]
		day := parts[len(parts)-1]
		layout = "2006_01_02"
		dateStr = year + "_" + month + "_" + day
	default:
		return time.Time{}, fmt.Errorf("unsupported pattern: %s", pattern)
	}

	date, err := time.Parse(layout, dateStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse date from %s: %w", dateStr, err)
	}

	return date, nil
}

// sanitizeFolderName removes invalid characters from folder names
func sanitizeFolderName(name string) string {
	// Replace common invalid characters
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return strings.TrimSpace(replacer.Replace(name))
}
