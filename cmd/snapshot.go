package cmd

import (
	"os"

	"github.com/fatih/color"
	"github.com/meliodas113/histree/internal"
	"github.com/spf13/cobra"
)

var snapshotCmd = &cobra.Command{
	Use:   "snapshot [message]",
	Short: "Create a manual snapshot of current directory state",
	Long: `Create a manual snapshot of the current directory state.
This is useful for marking important points in time that aren't Git commits.

Examples:
  histree snapshot "Before major refactor"
  histree snapshot "After fixing critical bug"
  histree snapshot`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		
		// Check if it's a Git repository
		_, err := internal.OpenGitRepo(dir)
		if err == nil {
			color.Yellow("Git repository detected. Consider using 'git commit' instead.")
			color.Yellow("This snapshot will be file-based only.")
		}

		message := "Manual snapshot"
		if len(args) > 0 {
			message = args[0]
		}

		// Create snapshot
		snapshot, err := internal.CreateSnapshot(dir, message)
		if err != nil {
			color.Red("Error creating snapshot: %v", err)
			os.Exit(1)
		}

		color.Green("✓ Snapshot created successfully!")
		color.Cyan("ID: %s", snapshot.ID)
		color.Cyan("Time: %s", snapshot.Date.Format("2006-01-02 15:04:05"))
		color.Cyan("Message: %s", snapshot.Message)
		color.Yellow("Use 'histree goto %s' to restore this state", snapshot.ID)
	},
}

func init() {
	rootCmd.AddCommand(snapshotCmd)
}
