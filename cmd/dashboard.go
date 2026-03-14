package cmd

import (
	"devfocus/internal/dashboard"
	"devfocus/internal/db"
	"fmt"

	"github.com/spf13/cobra"
)

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Show DevFocus dashboard",
	Run: func(cmd *cobra.Command, args []string) {

		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		dashboard.ShowDashboard()
	},
}

func init() {
	rootCmd.AddCommand(dashboardCmd)
}
