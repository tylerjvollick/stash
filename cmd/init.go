package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/tylervollick/stash/internal/config"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a .stash.yaml configuration file",
	Long: `Creates a .stash.yaml configuration file in the current directory.

The configuration file defines what media types to manage, where to store them,
and how to organize them.`,
	Run: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) {
	cwd, err := os.Getwd()
	checkError(err)

	// Check if config already exists
	configPath := filepath.Join(cwd, config.ConfigFileName)
	if _, err := os.Stat(configPath); err == nil {
		fmt.Printf("⚠️  %s already exists in this directory.\n", config.ConfigFileName)
		
		overwrite := false
		prompt := &survey.Confirm{
			Message: "Do you want to overwrite it?",
			Default: false,
		}
		err := survey.AskOne(prompt, &overwrite)
		checkError(err)
		
		if !overwrite {
			fmt.Println("Initialization cancelled.")
			return
		}
	}

	// Prompt for configuration
	fmt.Println("Let's set up your media management configuration.")
	fmt.Println()

	var mediaTypeName string
	err = survey.AskOne(&survey.Input{
		Message: "What type of media do you want to manage?",
		Default: "footage",
		Help:    "A name to identify this media type (e.g., 'footage', 'photos', 'raw')",
	}, &mediaTypeName, survey.WithValidator(survey.Required))
	checkError(err)

	var extensionsStr string
	err = survey.AskOne(&survey.Input{
		Message: "What file extensions (comma-separated)?",
		Default: ".MOV, .MP4",
		Help:    "File extensions to scan for (e.g., '.MOV, .MP4, .AVI')",
	}, &extensionsStr, survey.WithValidator(survey.Required))
	checkError(err)

	// Parse extensions
	extensions := []string{}
	for _, ext := range strings.Split(extensionsStr, ",") {
		ext = strings.TrimSpace(ext)
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		extensions = append(extensions, ext)
	}

	var destination string
	defaultDest := filepath.Join(cwd, mediaTypeName)
	err = survey.AskOne(&survey.Input{
		Message: "Destination folder:",
		Default: defaultDest,
		Help:    "Where files should be copied to",
	}, &destination, survey.WithValidator(survey.Required))
	checkError(err)

	// Expand path
	if strings.HasPrefix(destination, "~") {
		home, err := os.UserHomeDir()
		checkError(err)
		destination = filepath.Join(home, destination[1:])
	}
	destination = os.ExpandEnv(destination)

	// Check if destination exists, offer to create it
	if _, err := os.Stat(destination); os.IsNotExist(err) {
		create := false
		prompt := &survey.Confirm{
			Message: fmt.Sprintf("Destination '%s' does not exist. Create it?", destination),
			Default: true,
		}
		err := survey.AskOne(prompt, &create)
		checkError(err)

		if create {
			err = os.MkdirAll(destination, 0755)
			checkError(err)
			fmt.Printf("✓ Created destination folder: %s\n", destination)
		} else {
			fmt.Println("❌ Cannot proceed without a valid destination folder.")
			os.Exit(1)
		}
	}

	var folderStructure string
	err = survey.AskOne(&survey.Select{
		Message: "Folder structure pattern:",
		Options: []string{"YYYY_MM (Recommended)", "YYYY/MM", "YYYY_MM_DD", "YYYY/MM/DD"},
		Default: "YYYY_MM (Recommended)",
		Help:    "How to organize files by date",
	}, &folderStructure)
	checkError(err)

	// Remove the "(Recommended)" suffix
	folderStructure = strings.TrimSuffix(folderStructure, " (Recommended)")
	folderStructure = strings.TrimSpace(folderStructure)

	// Create config
	cfg := &config.Config{
		Version: 1,
		MediaTypes: []config.MediaType{
			{
				Name:              mediaTypeName,
				Extensions:        extensions,
				Destination:       destination,
				FolderStructure:   folderStructure,
				AllowEventFolder:  true,
			},
		},
		Options: config.Options{
			SkipExisting:       true,
			VerifyAfterCopy:    true,
			PreserveTimestamps: true,
			ShowProgress:       true,
		},
	}

	// Save config
	err = config.Save(cwd, cfg)
	checkError(err)

	fmt.Println()
	fmt.Printf("✓ Created %s successfully!\n", config.ConfigFileName)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("  1. Plug in an SD card or external drive")
	fmt.Println("  2. Run 'stash scan' to start copying files")
}
