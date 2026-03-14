package dashboard

import (
	"fmt"

	"devfocus/internal/session"

	"github.com/charmbracelet/lipgloss"
)

func ShowDashboard() {

	stats, err := session.GetTodayStats()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#39d353")).
		Render("DevFocus Dashboard")

	fmt.Println()
	fmt.Println(title)
	fmt.Println()

	total := 0

	for activity, duration := range stats {

		fmt.Printf("%-10s %d minutes\n", activity, duration)

		total += duration
	}

	fmt.Println()
	fmt.Println("Total coding today:", total, "minutes")
	fmt.Println()
}
