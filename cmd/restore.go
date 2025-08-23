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

var restoreCmd = &cobra.Command{
	Use:   "restore [id/date]",
	Short: "Restore current directory to a time point (DANGEROUS)",
	Long: `Restore the current directory to a time point. This is a DANGEROUS operation
that will modify your current files. Make sure to backup important changes first.

Examples:
  histree restore abc123
  histree restore 2024-01-15
  histree restore`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		points, err := internal.GetTimePoints(dir)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}

		var point internal.TimePoint
		if len(args) == 1 {
			point, err = internal.FindTimePointByID(points, args[0])
			if err != nil {
				color.Red("Error: %v", err)
				os.Exit(1)
			}
		} else {
			// TUI selection with warning
			app := tview.NewApplication()
			list := tview.NewList()
			list.SetBorder(true).SetTitle("⚠️  DANGEROUS: Select Time Point to Restore (Enter to Select, Esc to Quit)")
			
			for _, p := range points {
				list.AddItem(fmt.Sprintf("%s - %s", p.Date.Format("2006-01-02 15:04"), p.Message), p.ID, 0, nil)
			}
			
			selected := make(chan internal.TimePoint)
			list.SetSelectedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
				selected <- points[index]
				app.Stop()
			})
			list.SetDoneFunc(func() {
				app.Stop()
			})
			
			go func() {
				if err := app.SetRoot(list, true).Run(); err != nil {
					color.Red("Error: %v", err)
					os.Exit(1)
				}
			}()
			point = <-selected
		}

		// Final confirmation
		color.Red("⚠️  WARNING: This will RESTORE your current directory to %s", point.Date.Format("2006-01-02 15:04"))
		color.Red("All current changes will be LOST!")
		color.Yellow("Time point: %s", point.Message)
		
		fmt.Print("\nType 'YES' to confirm: ")
		var confirmation string
		fmt.Scanln(&confirmation)
		
		if strings.ToUpper(confirmation) != "YES" {
			color.Green("Restore cancelled.")
			return
		}

		// Perform the restore
		color.Yellow("Restoring directory to %s...", point.Date.Format("2006-01-02 15:04"))
		
		err = internal.RestoreDirectory(dir, point)
		if err != nil {
			color.Red("Error during restore: %v", err)
			os.Exit(1)
		}
		
		color.Green("✓ Directory successfully restored to %s", point.Date.Format("2006-01-02 15:04"))
		color.Yellow("Note: Consider using 'histree goto' for safe exploration in the future")
	},
}

func init() {
	rootCmd.AddCommand(restoreCmd)
}
