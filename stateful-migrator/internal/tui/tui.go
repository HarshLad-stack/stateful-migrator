package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss" // For pro styling
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF00")).
			Border(lipgloss.NormalBorder()).
			Padding(0, 1)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06D6A0"))

	warningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD166"))
)

func RenderDashboard(taskID string, status string, metrics string) string {
	header := titleStyle.Render(" 🛰️  TELEPORT-SDK v1.0 ")

	body := fmt.Sprintf(
		"\n%s %s\n%s %s\n%s %s\n",
		lipgloss.NewStyle().Bold(true).Render("TASK ID:"), infoStyle.Render(taskID),
		lipgloss.NewStyle().Bold(true).Render("STATUS :"), infoStyle.Render(status),
		lipgloss.NewStyle().Bold(true).Render("METRICS:"), metrics,
	)

	footer := warningStyle.Render("\n[M] Trigger Teleport  |  [Q] Emergency Quit")

	return header + body + footer
}
