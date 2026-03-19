package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config represents the .stash.yaml configuration
type Config struct {
	Version    int          `mapstructure:"version"`
	MediaTypes []MediaType  `mapstructure:"media_types"`
	Options    Options      `mapstructure:"options"`
}

// MediaType defines a type of media to manage
type MediaType struct {
	Name              string   `mapstructure:"name"`
	Extensions        []string `mapstructure:"extensions"`
	Destination       string   `mapstructure:"destination"`
	FolderStructure   string   `mapstructure:"folder_structure"`
	AllowEventFolder  bool     `mapstructure:"allow_event_folder"`
}

// Options defines global behavior settings
type Options struct {
	SkipExisting       bool `mapstructure:"skip_existing"`
	VerifyAfterCopy    bool `mapstructure:"verify_after_copy"`
	PreserveTimestamps bool `mapstructure:"preserve_timestamps"`
	ShowProgress       bool `mapstructure:"show_progress"`
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Version != 1 {
		return fmt.Errorf("unsupported config version: %d (expected 1)", c.Version)
	}

	if len(c.MediaTypes) == 0 {
		return fmt.Errorf("at least one media type must be defined")
	}

	for i, mt := range c.MediaTypes {
		if err := mt.Validate(); err != nil {
			return fmt.Errorf("media_types[%d]: %w", i, err)
		}
	}

	return nil
}

// Validate checks if the media type configuration is valid
func (mt *MediaType) Validate() error {
	if mt.Name == "" {
		return fmt.Errorf("name is required")
	}

	if len(mt.Extensions) == 0 {
		return fmt.Errorf("at least one extension is required")
	}

	// Ensure all extensions start with a dot
	for i, ext := range mt.Extensions {
		if !strings.HasPrefix(ext, ".") {
			mt.Extensions[i] = "." + ext
		}
	}

	if mt.Destination == "" {
		return fmt.Errorf("destination is required")
	}

	// Expand environment variables and home directory
	mt.Destination = os.ExpandEnv(mt.Destination)
	if strings.HasPrefix(mt.Destination, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to expand home directory: %w", err)
		}
		mt.Destination = filepath.Join(home, mt.Destination[1:])
	}

	// Check if destination exists
	if _, err := os.Stat(mt.Destination); os.IsNotExist(err) {
		return fmt.Errorf("destination does not exist: %s", mt.Destination)
	}

	// Validate folder structure pattern
	validPatterns := []string{"YYYY_MM", "YYYY/MM", "YYYY_MM_DD", "YYYY/MM/DD"}
	valid := false
	for _, pattern := range validPatterns {
		if mt.FolderStructure == pattern {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid folder_structure: %s (must be one of: %v)", 
			mt.FolderStructure, validPatterns)
	}

	return nil
}

// DefaultConfig returns a config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Version: 1,
		MediaTypes: []MediaType{
			{
				Name:              "footage",
				Extensions:        []string{".MOV", ".mov", ".MP4", ".mp4"},
				Destination:       "./footage",
				FolderStructure:   "YYYY_MM",
				AllowEventFolder:  true,
			},
		},
		Options: Options{
			SkipExisting:       true,
			VerifyAfterCopy:    true,
			PreserveTimestamps: true,
			ShowProgress:       true,
		},
	}
}
