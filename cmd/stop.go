package cmd

import (
	"fmt"

	"devfocus/internal/db"
	"devfocus/internal/session"

	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the active session",
	Long:  "Stop the currently running DevFocus tracking session and calculate duration.",
	Run: func(cmd *cobra.Command, args []string) {

		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		err = session.StopSession()
		if err != nil {
			fmt.Println("Error:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
