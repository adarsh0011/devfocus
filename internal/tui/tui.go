package tui

import (
	"fmt"

	"devfocus/internal/session"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	stats map[string]int
}

func initialModel() model {

	stats, _ := session.GetTodayStats()

	return model{
		stats: stats,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.KeyMsg:

		switch msg.String() {

		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m model) View() string {

	s := "\nDevFocus Dashboard\n"
	s += "------------------\n\n"

	total := 0

	for activity, minutes := range m.stats {

		s += fmt.Sprintf("%-10s %d minutes\n", activity, minutes)

		total += minutes
	}

	s += "\nTotal today: "
	s += fmt.Sprintf("%d minutes\n", total)

	s += "\n\nPress q to quit\n"

	return s
}

func Run() {

	p := tea.NewProgram(initialModel())

	if err := p.Start(); err != nil {
		fmt.Println("Error:", err)
	}
}
