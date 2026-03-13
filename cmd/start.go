package cmd

import (
	"fmt"

	"devfocus/internal/db"
	"devfocus/internal/session"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start [activity]",
	Short: "Start tracking an activity",
	Long:  "Start a DevFocus tracking session for an activity like coding, dsa, reading, or learning.",
	Run: func(cmd *cobra.Command, args []string) {

		if len(args) == 0 {
			fmt.Println("Please provide an activity")
			return
		}

		activity := args[0]

		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		err = session.StartSession(activity)
		if err != nil {
			fmt.Println("Error:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
