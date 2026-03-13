package cmd

import (
	"fmt"

	"devfocus/internal/db"
	"devfocus/internal/git"
	"devfocus/internal/session"

	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync coding activity",
	Long:  "Sync coding activity from git commits.",
	Run: func(cmd *cobra.Command, args []string) {

		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		commits, err := git.GetTodayCommits()
		if err != nil {
			fmt.Println("Git error:", err)
			return
		}

		if commits == 0 {
			fmt.Println("No commits today.")
			return
		}

		duration := commits * 20

		err = session.StartSession("coding")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("✔", commits, "commits detected")
		fmt.Println("✔", duration, "minutes recorded")
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
