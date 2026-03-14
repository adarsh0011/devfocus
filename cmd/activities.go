package cmd

import (
	"fmt"

	"devfocus/internal/activities"
	"devfocus/internal/db"

	"github.com/spf13/cobra"
)

var activitiesCmd = &cobra.Command{
	Use:   "activities",
	Short: "Manage activities",
}

var addCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add activity",
	Run: func(cmd *cobra.Command, args []string) {

		db.InitDB()

		err := activities.AddActivity(args[0])
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Activity added:", args[0])
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List activities",
	Run: func(cmd *cobra.Command, args []string) {

		db.InitDB()

		list, err := activities.ListActivities()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println()
		fmt.Println("Activities")
		fmt.Println("----------")

		for _, a := range list {
			fmt.Println("-", a)
		}

		fmt.Println()
	},
}

var removeCmd = &cobra.Command{
	Use:   "remove [name]",
	Short: "Remove activity",
	Run: func(cmd *cobra.Command, args []string) {

		db.InitDB()

		err := activities.RemoveActivity(args[0])
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Activity removed:", args[0])
	},
}

func init() {

	rootCmd.AddCommand(activitiesCmd)

	activitiesCmd.AddCommand(addCmd)
	activitiesCmd.AddCommand(listCmd)
	activitiesCmd.AddCommand(removeCmd)
}
