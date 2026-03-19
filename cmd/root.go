package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "stash",
	Short: "A CLI tool for managing media files on SD cards and external drives",
	Long: `Stash helps you organize and backup media files (photos and videos) 
from SD cards and external hard drives to your destination storage.

It can scan for new files, detect duplicates, and organize files by date.`,
	Version: "0.1.0",
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
}

// checkError is a helper to print errors and exit
func checkError(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
