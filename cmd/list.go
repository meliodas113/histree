package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/meliodas113/histree/internal"
	"github.com/rivo/tview"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available time points",
	Long: `List all available time points in the current directory.
Time points can come from Git commits or file modification times.

Examples:
  histree list                    # Interactive TUI
  histree list --format=table    # Table format
  histree list --format=json     # JSON format
  histree list --limit=10        # Limit to 10 most recent`,
	Run: func(cmd *cobra.Command, args []string) {
		// Load configuration
		config, err := internal.LoadConfig()
		if err != nil {
			color.Yellow("Warning: Using default configuration: %v", err)
			config = internal.DefaultConfig()
		}

		// Check flags
		format, _ := cmd.Flags().GetString("format")
		limit, _ := cmd.Flags().GetInt("limit")
		verbose, _ := cmd.Flags().GetBool("verbose")

		if verbose {
			color.Cyan("Scanning directory for time points...")
		}

		dir, _ := os.Getwd()
		points, err := internal.GetTimePoints(dir)
		if err != nil {
			// Provide helpful error messages
			if strings.Contains(err.Error(), "not a git repository") {
				color.Red("Error: %v", err)
				color.Yellow("Tip: This directory is not a Git repository.")
				color.Yellow("Histree will use file modification times instead.")
				color.Yellow("Run 'git init' to enable Git history tracking.")
			} else {
				color.Red("Error: %v", err)
			}
			os.Exit(1)
		}

		if len(points) == 0 {
			color.Green("No time points found.")
			color.Yellow("Tip: Make some changes to files or create Git commits to see time points.")
			return
		}

		// Apply limit if specified
		if limit > 0 && limit < len(points) {
			points = points[len(points)-limit:]
		}

		// Handle different output formats
		switch format {
		case "json":
			outputJSON(points)
		case "table":
			outputTable(points)
		default:
			// Default: Interactive TUI
			runInteractiveList(points, config)
		}
	},
}

func init() {
	listCmd.Flags().StringP("format", "f", "tui", "Output format: tui, table, json")
	listCmd.Flags().IntP("limit", "l", 0, "Limit number of time points shown")
}

func outputJSON(points []internal.TimePoint) {
	// Simple JSON output (in a real implementation, use proper JSON encoder)
	fmt.Println("[")
	for i, p := range points {
		fmt.Printf("  {\n")
		fmt.Printf("    \"id\": \"%s\",\n", p.ID)
		fmt.Printf("    \"date\": \"%s\",\n", p.Date.Format("2006-01-02T15:04:05Z07:00"))
		fmt.Printf("    \"message\": \"%s\",\n", p.Message)
		fmt.Printf("    \"type\": \"%s\"\n", p.Type)
		if i < len(points)-1 {
			fmt.Printf("  },\n")
		} else {
			fmt.Printf("  }\n")
		}
	}
	fmt.Println("]")
}

func outputTable(points []internal.TimePoint) {
	// Simple table output
	color.Cyan("ID                    | Date                | Type  | Message")
	color.Cyan("----------------------|---------------------|-------|------------------")

	for _, p := range points {
		id := p.ID
		if len(id) > 20 {
			id = id[:17] + "..."
		}

		date := p.Date.Format("2006-01-02 15:04")
		msg := p.Message
		if len(msg) > 18 {
			msg = msg[:15] + "..."
		}

		fmt.Printf("%-20s | %-19s | %-5s | %s\n", id, date, p.Type, msg)
	}
}

func runInteractiveList(points []internal.TimePoint, config *internal.Config) {
	// TUI for interactive list.
	app := tview.NewApplication()
	list := tview.NewList()
	list.SetBorder(true).SetTitle(fmt.Sprintf("Time Points (%d found) - Arrow Keys to Navigate, Enter to View Details, Esc to Quit", len(points)))

	// Add items with type indicators
	for _, p := range points {
		icon := "📁"
		if p.Type == "git" {
			icon = "🔀"
		} else if p.Type == "snapshot" {
			icon = "📸"
		}

		mainText := fmt.Sprintf("%s %s - %s", icon, p.Date.Format(config.DateFormat), p.Message)
		secondaryText := fmt.Sprintf("ID: %s | Type: %s", p.ID, p.Type)

		list.AddItem(mainText, secondaryText, 0, nil)
	}

	list.SetSelectedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
		point := points[index]
		color.Cyan("Selected: %s", point.Message)
		color.Cyan("Date: %s", point.Date.Format(config.DateFormat))
		color.Cyan("ID: %s", point.ID)
		color.Cyan("Type: %s", point.Type)

		if point.Type == "git" {
			color.Yellow("Use 'histree goto %s' to explore this commit", point.ID)
		} else {
			color.Yellow("Use 'histree goto %s' to explore this time point", point.ID)
		}

		app.Stop()
	})

	list.SetDoneFunc(func() {
		app.Stop()
	})

	if err := app.SetRoot(list, true).Run(); err != nil {
		color.Red("Error: %v", err)
		os.Exit(1)
	}
}
