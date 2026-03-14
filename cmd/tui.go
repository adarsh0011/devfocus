package cmd

import (
	"devfocus/internal/db"
	"devfocus/internal/tui"
	"fmt"

	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Open DevFocus interactive dashboard",
	Run: func(cmd *cobra.Command, args []string) {

		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		tui.Run()
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
