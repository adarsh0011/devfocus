package cmd

import (
	"fmt"
	"time"

	"devfocus/internal/db"
	"devfocus/internal/session"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var heatmapCmd = &cobra.Command{
	Use:   "heatmap",
	Short: "Show productivity heatmap",
	Long:  "Displays a GitHub-style heatmap of productivity.",
	Run: func(cmd *cobra.Command, args []string) {

		err := db.InitDB()
		if err != nil {
			fmt.Println("Database error:", err)
			return
		}

		data, err := session.GetHeatmapData()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		empty := lipgloss.NewStyle().Background(lipgloss.Color("#2d333b")).Render("  ")
		light := lipgloss.NewStyle().Background(lipgloss.Color("#0e4429")).Render("  ")
		medium := lipgloss.NewStyle().Background(lipgloss.Color("#26a641")).Render("  ")
		heavy := lipgloss.NewStyle().Background(lipgloss.Color("#39d353")).Render("  ")

		fmt.Println()
		fmt.Println("Last 30 Days")
		fmt.Println()

		today := time.Now()

		for i := 29; i >= 0; i-- {

			date := today.AddDate(0, 0, -i)
			key := date.Format("2006-01-02")

			duration := data[key]

			block := empty

			if duration > 0 && duration <= 30 {
				block = light
			} else if duration > 30 && duration <= 60 {
				block = medium
			} else if duration > 60 {
				block = heavy
			}

			fmt.Print(block, " ")

			if (29-i+1)%7 == 0 {
				fmt.Println()
			}
		}

		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(heatmapCmd)
}
