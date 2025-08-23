package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/fatih/color"
	"github.com/meliodas113/histree/internal"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config [key] [value]",
	Short: "View or modify configuration settings",
	Long: `View or modify configuration settings for histree.

Examples:
  histree config                    # Show all settings
  histree config sandbox_dir       # Show specific setting
  histree config verbose true      # Set setting
  histree config cache_duration 10m # Set duration setting

Available settings:
  - sandbox_dir: Directory for sandbox operations
  - date_format: Date format for display
  - cache_duration: How long to cache file info
  - verbose: Enable verbose logging
  - git_mode: Enable Git history tracking
  - file_mode: Enable file modification tracking`,
	Args: cobra.MaximumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		config, err := internal.LoadConfig()
		if err != nil {
			color.Red("Error loading config: %v", err)
			os.Exit(1)
		}

		if len(args) == 0 {
			// Show all settings
			showConfig(config)
		} else if len(args) == 1 {
			// Show specific setting
			showConfigValue(config, args[0])
		} else {
			// Set setting
			setConfigValue(config, args[0], args[1])
		}
	},
}

func showConfig(config *internal.Config) {
	color.Cyan("Histree Configuration:")
	color.Cyan("======================")

	// Convert to JSON for pretty printing
	data, _ := json.MarshalIndent(config, "", "  ")
	fmt.Println(string(data))
}

func showConfigValue(config *internal.Config, key string) {
	switch key {
	case "sandbox_dir":
		color.Cyan("sandbox_dir: %s", config.SandboxDir)
	case "date_format":
		color.Cyan("date_format: %s", config.DateFormat)
	case "cache_duration":
		color.Cyan("cache_duration: %v", config.CacheDuration)
	case "verbose":
		color.Cyan("verbose: %t", config.Verbose)
	case "git_mode":
		color.Cyan("git_mode: %t", config.GitMode)
	case "file_mode":
		color.Cyan("file_mode: %t", config.FileMode)
	default:
		color.Red("Unknown setting: %s", key)
		color.Yellow("Available settings: sandbox_dir, date_format, cache_duration, verbose, git_mode, file_mode")
	}
}

func setConfigValue(config *internal.Config, key, value string) {
	updates := make(map[string]interface{})

	switch key {
	case "sandbox_dir":
		updates["sandbox_dir"] = value
	case "date_format":
		updates["date_format"] = value
	case "cache_duration":
		if duration, err := time.ParseDuration(value); err == nil {
			updates["cache_duration"] = duration
		} else {
			color.Red("Invalid duration format: %s", value)
			color.Yellow("Examples: 5m, 10s, 1h")
			os.Exit(1)
		}
	case "verbose":
		if b, err := strconv.ParseBool(value); err == nil {
			updates["verbose"] = b
		} else {
			color.Red("Invalid boolean value: %s", value)
			color.Yellow("Use 'true' or 'false'")
			os.Exit(1)
		}
	case "git_mode":
		if b, err := strconv.ParseBool(value); err == nil {
			updates["git_mode"] = b
		} else {
			color.Red("Invalid boolean value: %s", value)
			color.Yellow("Use 'true' or 'false'")
			os.Exit(1)
		}
	case "file_mode":
		if b, err := strconv.ParseBool(value); err == nil {
			updates["file_mode"] = b
		} else {
			color.Red("Invalid boolean value: %s", value)
			color.Yellow("Use 'true' or 'false'")
			os.Exit(1)
		}
	default:
		color.Red("Unknown setting: %s", key)
		color.Yellow("Available settings: sandbox_dir, date_format, cache_duration, verbose, git_mode, file_mode")
		os.Exit(1)
	}

	if err := internal.UpdateConfig(updates); err != nil {
		color.Red("Error updating config: %v", err)
		os.Exit(1)
	}

	color.Green("✓ Configuration updated successfully!")
}

func init() {
	rootCmd.AddCommand(configCmd)
}
