package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/meliodas113/histree/internal"
	"github.com/rivo/tview"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available time points",
	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		points, err := internal.GetTimePoints(dir)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}
		if len(points) == 0 {
			color.Green("No time points found.")
			return
		}

		// TUI for interactive list.
		app := tview.NewApplication()
		list := tview.NewList()
		list.SetBorder(true).SetTitle("Time Points (Arrow Keys to Navigate, Enter to View Details, Esc to Quit)")
		for _, p := range points {
			list.AddItem(fmt.Sprintf("%s - %s", p.Date.Format("2006-01-02 15:04"), p.Message), p.ID, 0, nil)
		}
		list.SetSelectedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
			color.Cyan("Selected: %s (%s)", mainText, secondaryText)
			app.Stop()
		})
		list.SetDoneFunc(func() {
			app.Stop()
		})
		if err := app.SetRoot(list, true).Run(); err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}
	},
}
