package cmd

import (
	"fmt"
	"sort"

	"devfocus/internal/db"
	"devfocus/internal/session"

	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show today's productivity stats",
	Long:  "Displays total time spent on each activity today from the DevFocus database.",
	Run: func(cmd *cobra.Command, args []string) {

		// Initialize database
		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		// Fetch today's stats
		stats, err := session.GetTodayStats()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		if len(stats) == 0 {
			fmt.Println("\nNo activity recorded today.\n")
			return
		}

		fmt.Println()
		fmt.Println("Today's Productivity")
		fmt.Println("--------------------")

		// Sort activities alphabetically for stable output
		activities := make([]string, 0, len(stats))
		for activity := range stats {
			activities = append(activities, activity)
		}
		sort.Strings(activities)

		total := 0

		for _, activity := range activities {

			duration := stats[activity]

			fmt.Printf("%-12s %d minutes\n", activity, duration)

			total += duration
		}

		fmt.Println("--------------------")
		fmt.Printf("Total         %d minutes\n\n", total)
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
