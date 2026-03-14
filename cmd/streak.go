package cmd

import (
	"fmt"

	"devfocus/internal/db"
	"devfocus/internal/session"

	"github.com/spf13/cobra"
)

var streakCmd = &cobra.Command{
	Use:   "streak",
	Short: "Show activity streak",
	Run: func(cmd *cobra.Command, args []string) {

		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		current, best, err := session.GetStreak()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println()
		fmt.Println("DevFocus Streak")
		fmt.Println("---------------")
		fmt.Println("Current streak:", current, "days")
		fmt.Println("Best streak:   ", best, "days")
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(streakCmd)
}
