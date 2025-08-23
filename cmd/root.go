package cmd

import (
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "histree",
	Short: "CLI to time travel through directory history",
	Long: `Histree lets you restore and explore past states of a directory using Git or file mod times.

Features:
  • Interactive TUI for time point selection
  • Safe sandbox restoration for exploration
  • Enhanced diff functionality with content comparison
  • Manual snapshot creation
  • Configuration management
  • Cross-platform compatibility

Use 'histree <command> --help' for more information about a command.`,
	Version: "1.0.0",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		// Provide helpful error messages
		if strings.Contains(err.Error(), "unknown command") {
			color.Red("Error: %v", err)
			color.Yellow("\nAvailable commands:")
			color.Yellow("  list     - List available time points")
			color.Yellow("  goto     - Restore to time point in sandbox")
			color.Yellow("  diff     - Diff against a time point")
			color.Yellow("  snapshot - Create manual snapshot")
			color.Yellow("  restore  - Restore directory (DANGEROUS)")
			color.Yellow("  config   - Manage configuration")
			color.Yellow("\nUse 'histree --help' for more information")
		} else {
			color.Red("Error: %v", err)
		}
		os.Exit(1)
	}
}

func init() {
	// Add all commands
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(gotoCmd)
	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(snapshotCmd)
	rootCmd.AddCommand(restoreCmd)
	rootCmd.AddCommand(configCmd)

	// Add global flags
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose logging")
	rootCmd.PersistentFlags().StringP("config", "c", "", "Config file path")
}
