package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/tylervollick/stash/internal/config"
	"github.com/tylervollick/stash/internal/copier"
	"github.com/tylervollick/stash/internal/scanner"
	"github.com/tylervollick/stash/pkg/media"
)

var scanCmd = &cobra.Command{
	Use:   "scan [source]",
	Short: "Scan source for new media files and copy them",
	Long: `Scans a source directory (or auto-detects removable volumes) for media files,
checks for duplicates, and copies new files to the destination.`,
	Run: runScan,
}

func init() {
	rootCmd.AddCommand(scanCmd)
}

func runScan(cmd *cobra.Command, args []string) {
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

	// Determine source path
	var sourcePath string
	if len(args) > 0 {
		sourcePath = args[0]
	} else {
		// Auto-detect volumes
		fmt.Println("Detecting volumes...")
		volumes, err := scanner.DetectVolumes()
		checkError(err)

		if len(volumes) == 0 {
			fmt.Println("❌ No removable volumes found")
			fmt.Println("Please plug in an SD card or specify a source path: stash scan /path/to/source")
			os.Exit(1)
		}

		if len(volumes) == 1 {
			sourcePath = volumes[0].Path
			fmt.Printf("Found 1 volume: %s\n", volumes[0].Name)
		} else {
			// Multiple volumes, prompt user to select
			options := make([]string, len(volumes))
			for i, vol := range volumes {
				options[i] = fmt.Sprintf("%s (%s)", vol.Name, vol.Path)
			}

			var selected string
			prompt := &survey.Select{
				Message: "Select source volume:",
				Options: options,
			}
			err := survey.AskOne(prompt, &selected)
			checkError(err)

			// Extract path from selection
			for _, vol := range volumes {
				if strings.Contains(selected, vol.Path) {
					sourcePath = vol.Path
					break
				}
			}
		}
	}

	fmt.Printf("\nScanning %s...\n", sourcePath)

	// Create scanner
	scan := scanner.NewScanner(mediaType.Extensions)

	// Build index of existing files in destination
	fmt.Println("Building index of existing files...")
	index := scanner.NewFileIndex()
	err = index.BuildIndex(mediaType.Destination, mediaType.Extensions)
	checkError(err)

	// Scan source
	result, err := scan.Scan(sourcePath, nil)
	checkError(err)

	// Categorize files
	var newFiles []*media.FileInfo
	var existingFiles []*media.FileInfo

	for _, file := range result.Files {
		exists, _ := index.Exists(file)
		if exists {
			existingFiles = append(existingFiles, file)
		} else {
			newFiles = append(newFiles, file)
		}
	}

	// Calculate sizes
	var newSize int64
	for _, f := range newFiles {
		newSize += f.Size
	}

	// Print summary
	fmt.Println("\n" + strings.Repeat("━", 50))
	fmt.Println("Scan Complete")
	fmt.Println(strings.Repeat("━", 50))
	fmt.Printf("- %d Files Scanned\n", result.Total)
	fmt.Printf("- %d New %s Files (%.1f GB)\n", len(newFiles), strings.ToUpper(strings.Join(mediaType.Extensions, ", ")), float64(newSize)/(1024*1024*1024))
	fmt.Printf("- %d Existing %s Files\n", len(existingFiles), strings.ToUpper(strings.Join(mediaType.Extensions, ", ")))
	fmt.Println()

	if len(newFiles) == 0 {
		fmt.Println("✓ No new files to copy!")
		return
	}

	// Ask if user wants to copy
	copy := false
	prompt := &survey.Confirm{
		Message: fmt.Sprintf("Copy %d new files to %s?", len(newFiles), mediaType.Destination),
		Default: true,
	}
	err = survey.AskOne(prompt, &copy)
	checkError(err)

	if !copy {
		fmt.Println("Copy cancelled.")
		return
	}

	// Ask for optional event name
	var eventName string
	if mediaType.AllowEventFolder {
		prompt := &survey.Input{
			Message: "Name the event folder (optional, press Enter to skip):",
		}
		survey.AskOne(prompt, &eventName)
	}

	// Generate destination paths
	destPaths := make([]string, len(newFiles))
	for i, file := range newFiles {
		folderPath := media.GeneratePath(
			mediaType.Destination,
			file.CreatedAt,
			mediaType.FolderStructure,
			eventName,
		)
		destPaths[i] = filepath.Join(folderPath, file.Name)
	}

	// Show final destination
	exampleDest := filepath.Dir(destPaths[0])
	fmt.Printf("\n📁 Files will be copied to: %s\n", exampleDest)

	// Final confirmation
	proceed := false
	prompt2 := &survey.Confirm{
		Message: "Proceed with copy?",
		Default: true,
	}
	err = survey.AskOne(prompt2, &proceed)
	checkError(err)

	if !proceed {
		fmt.Println("Copy cancelled.")
		return
	}

	// Create copier
	cp := copier.NewCopier(cfg.Options.PreserveTimestamps, cfg.Options.VerifyAfterCopy)

	// Copy files
	fmt.Println("\nCopying files...")
	results, err := cp.CopyFiles(newFiles, destPaths, cfg.Options.ShowProgress)
	checkError(err)

	// Count successes and failures
	var successCount, failCount int
	for _, res := range results {
		if res.Error == nil {
			successCount++
		} else {
			failCount++
		}
	}

	fmt.Println("\n" + strings.Repeat("━", 50))
	fmt.Println("Copy Complete")
	fmt.Println(strings.Repeat("━", 50))
	fmt.Printf("✓ %d files copied successfully\n", successCount)
	if failCount > 0 {
		fmt.Printf("❌ %d files failed\n", failCount)
	}
	fmt.Println()
	fmt.Println("Run 'stash comb' to reorganize any misplaced files.")
}
