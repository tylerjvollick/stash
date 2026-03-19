package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/tylervollick/stash/internal/config"
	"github.com/tylervollick/stash/internal/scanner"
)

var combCmd = &cobra.Command{
	Use:   "comb",
	Short: "Reorganize misplaced files based on their creation dates",
	Long: `Scans the destination folder for files that are in the wrong date folder
and moves them to the correct location based on their EXIF/creation date.

⚠️  Warning: Moving files may break video project imports!`,
	Run: runComb,
}

func init() {
	rootCmd.AddCommand(combCmd)
}

func runComb(cmd *cobra.Command, args []string) {
	// Find config
	configDir, err := config.FindConfig()
	checkError(err)

	// Load config
	cfg, err := config.Load(configDir)
	checkError(err)

	// For now, use the first media type
	if len(cfg.MediaTypes) == 0 {
		fmt.Println("❌ No media types configured")
		os.Exit(1)
	}
	mediaType := cfg.MediaTypes[0]

	fmt.Printf("Scanning %s for misplaced files...\n", mediaType.Destination)

	// Create analyzer
	analyzer := scanner.NewAnalyzer(mediaType.FolderStructure, mediaType.Extensions)

	// Find misplaced files
	misplaced, err := analyzer.FindMisplacedFiles(mediaType.Destination)
	checkError(err)

	if len(misplaced) == 0 {
		fmt.Println("\n✓ All files are in the correct folders!")
		return
	}

	// Print move plan
	fmt.Println("\n" + strings.Repeat("━", 70))
	fmt.Printf("Found %d misplaced files based on creation dates:\n", len(misplaced))
	fmt.Println(strings.Repeat("━", 70))
	fmt.Println("\nMove Plan:")
	
	// Group by current folder for cleaner output
	folderGroups := make(map[string][]*scanner.MisplacedFile)
	for _, file := range misplaced {
		currentDir := filepath.Dir(file.CurrentPath)
		folderGroups[currentDir] = append(folderGroups[currentDir], file)
	}

	// Show up to 10 examples
	count := 0
	maxShow := 10
	for currentDir, files := range folderGroups {
		for _, file := range files {
			if count >= maxShow {
				break
			}
			
			expectedDir := filepath.Dir(file.ExpectedPath)
			relCurrent := strings.TrimPrefix(currentDir, mediaType.Destination+"/")
			relExpected := strings.TrimPrefix(expectedDir, mediaType.Destination+"/")
			
			fmt.Printf("  %s → %s\n", relCurrent, relExpected)
			fmt.Printf("    %s\n", filepath.Base(file.CurrentPath))
			count++
		}
		if count >= maxShow {
			break
		}
	}

	if len(misplaced) > maxShow {
		fmt.Printf("\n  ... and %d more files\n", len(misplaced)-maxShow)
	}

	// Warning
	fmt.Println("\n⚠️  Warning: Moving files may break video project imports!")

	// Confirm
	proceed := false
	prompt := &survey.Confirm{
		Message: "Proceed with reorganization?",
		Default: false,
	}
	err = survey.AskOne(prompt, &proceed)
	checkError(err)

	if !proceed {
		fmt.Println("Reorganization cancelled.")
		return
	}

	// Move files
	fmt.Println("\nMoving files...")
	
	successCount := 0
	failCount := 0

	for i, file := range misplaced {
		// Create destination directory
		destDir := filepath.Dir(file.ExpectedPath)
		if err := os.MkdirAll(destDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directory %s: %v\n", destDir, err)
			failCount++
			continue
		}

		// Move file
		if err := os.Rename(file.CurrentPath, file.ExpectedPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error moving %s: %v\n", file.CurrentPath, err)
			failCount++
			continue
		}

		successCount++
		
		// Show progress
		if (i+1)%10 == 0 || i == len(misplaced)-1 {
			fmt.Printf("\rMoved %d/%d files...", successCount, len(misplaced))
		}
	}

	fmt.Println("\n\n" + strings.Repeat("━", 50))
	fmt.Println("Reorganization Complete")
	fmt.Println(strings.Repeat("━", 50))
	fmt.Printf("✓ Successfully moved %d files\n", successCount)
	if failCount > 0 {
		fmt.Printf("❌ %d files failed\n", failCount)
	}
}
