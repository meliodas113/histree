package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/meliodas113/histree/internal"
	"github.com/rivo/tview"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff [id/date]",
	Short: "Diff current directory against a time point",
	Args:  cobra.MaximumNArgs(1),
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
			// TUI selection.
			app := tview.NewApplication()
			list := tview.NewList()
			list.SetBorder(true).SetTitle("Select Time Point for Diff (Enter to Select, Esc to Quit)")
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

		diff, err := internal.DiffStates(dir, point)
		if err != nil {
			color.Red("Error: %v", err)
			os.Exit(1)
		}
		color.Cyan("Diff against %s:", point.Date.Format("2006-01-02"))
		fmt.Println(diff)
	},
}
