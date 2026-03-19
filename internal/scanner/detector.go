package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Volume represents a storage volume
type Volume struct {
	Path        string
	Name        string
	SizeGB      float64
	IsRemovable bool
}

// DetectVolumes finds all available volumes on the system
func DetectVolumes() ([]Volume, error) {
	switch runtime.GOOS {
	case "darwin":
		return detectMacVolumes()
	case "windows":
		return detectWindowsVolumes()
	case "linux":
		return detectLinuxVolumes()
	default:
		return nil, fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

// detectMacVolumes finds volumes on macOS
func detectMacVolumes() ([]Volume, error) {
	volumesPath := "/Volumes"
	
	entries, err := os.ReadDir(volumesPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read /Volumes: %w", err)
	}

	var volumes []Volume
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()
		path := filepath.Join(volumesPath, name)

		// Skip macOS system volumes
		if name == "Macintosh HD" || strings.HasPrefix(name, "Macintosh HD") {
			continue
		}

		// Get volume size
		var sizeGB float64
		if info, err := os.Stat(path); err == nil {
			_ = info // Size calculation is complex on macOS, skip for now
			sizeGB = 0 // Placeholder
		}

		volumes = append(volumes, Volume{
			Path:        path,
			Name:        name,
			SizeGB:      sizeGB,
			IsRemovable: true, // Assume all non-system volumes are removable
		})
	}

	return volumes, nil
}

// detectWindowsVolumes finds volumes on Windows
func detectWindowsVolumes() ([]Volume, error) {
	// Check drive letters from A to Z
	var volumes []Volume
	
	for drive := 'A'; drive <= 'Z'; drive++ {
		drivePath := fmt.Sprintf("%c:\\", drive)
		
		// Check if drive exists
		if _, err := os.Stat(drivePath); os.IsNotExist(err) {
			continue
		}

		// Skip C: drive (system drive)
		if drive == 'C' {
			continue
		}

		volumes = append(volumes, Volume{
			Path:        drivePath,
			Name:        fmt.Sprintf("Drive %c:", drive),
			SizeGB:      0,
			IsRemovable: true,
		})
	}

	return volumes, nil
}

// detectLinuxVolumes finds volumes on Linux
func detectLinuxVolumes() ([]Volume, error) {
	// Common mount points on Linux
	mountPoints := []string{"/media", "/mnt"}
	
	var volumes []Volume
	
	for _, mountPoint := range mountPoints {
		entries, err := os.ReadDir(mountPoint)
		if err != nil {
			continue // Mount point might not exist
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			// Check if it's a mount point
			path := filepath.Join(mountPoint, entry.Name())
			if _, err := os.Stat(path); err == nil {
				volumes = append(volumes, Volume{
					Path:        path,
					Name:        entry.Name(),
					SizeGB:      0,
					IsRemovable: true,
				})
			}
		}
	}

	return volumes, nil
}

// FindVolume searches for a volume by path
func FindVolume(path string) (*Volume, error) {
	volumes, err := DetectVolumes()
	if err != nil {
		return nil, err
	}

	// Clean the input path
	path = filepath.Clean(path)

	for _, vol := range volumes {
		if vol.Path == path || strings.HasPrefix(path, vol.Path) {
			return &vol, nil
		}
	}

	return nil, fmt.Errorf("volume not found: %s", path)
}
