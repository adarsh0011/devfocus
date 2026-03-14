package cmd

import (
	"fmt"
	"strconv"

	"devfocus/internal/db"
	"devfocus/internal/goals"
	"devfocus/internal/session"

	"github.com/spf13/cobra"
)

var goalCmd = &cobra.Command{
	Use:   "goal",
	Short: "Manage productivity goals",
}

var goalSetCmd = &cobra.Command{
	Use:   "set [activity] [minutes]",
	Short: "Set daily goal",
	Run: func(cmd *cobra.Command, args []string) {

		if len(args) < 2 {
			fmt.Println("Usage: devfocus goal set <activity> <minutes>")
			return
		}

		activity := args[0]

		minutes, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Minutes must be a number")
			return
		}

		db.InitDB()

		err = goals.SetGoal(activity, minutes)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Goal set:", activity, minutes, "minutes")
	},
}

var goalStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show goal progress",
	Run: func(cmd *cobra.Command, args []string) {

		db.InitDB()

		goalsMap, err := goals.GetGoals()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		stats, _ := session.GetTodayStats()

		fmt.Println()
		fmt.Println("Daily Goals")
		fmt.Println("-----------")

		for activity, target := range goalsMap {

			progress := stats[activity]
			remaining := target - progress

			if remaining < 0 {
				remaining = 0
			}

			fmt.Printf(
				"%s: %d / %d minutes (remaining %d)\n",
				activity,
				progress,
				target,
				remaining,
			)
		}

		fmt.Println()
	},
}

func init() {

	rootCmd.AddCommand(goalCmd)

	goalCmd.AddCommand(goalSetCmd)
	goalCmd.AddCommand(goalStatusCmd)
}
