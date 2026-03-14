package cmd

import (
	"fmt"
	"strconv"

	"devfocus/internal/db"
	"devfocus/internal/session"

	"github.com/spf13/cobra"
)

var quickCmd = &cobra.Command{
	Use:   "quick [activity] [minutes]",
	Short: "Quickly log work without start/stop",
	Run: func(cmd *cobra.Command, args []string) {

		if len(args) < 2 {
			fmt.Println("Usage: devfocus quick <activity> <minutes>")
			return
		}

		activity := args[0]

		minutes, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Minutes must be a number")
			return
		}

		err = db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		err = session.QuickSession(activity, minutes)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Logged", minutes, "minutes for", activity)
	},
}

func init() {
	rootCmd.AddCommand(quickCmd)
}
