package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "histree",
	Short: "CLI to time travel through directory history",
	Long:  `Histree lets you restore and explore past states of a directory using Git or file mod times.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(gotoCmd)
	rootCmd.AddCommand(diffCmd)
}
