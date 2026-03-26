package tui

import "github.com/charmbracelet/lipgloss"

var (
	borderColorDefault = lipgloss.Color("240")
	accentColor        = lipgloss.Color("#7D56F4")

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#545454")).
			Render

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Padding(0, 1)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Padding(0, 1)

	panelHeaderStyle = lipgloss.NewStyle().
				Foreground(accentColor).
				Bold(true).
				Padding(0, 1)

	suggestionStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("238")).
			Foreground(lipgloss.Color("255")).
			Padding(0, 1)

	selectedSuggestionStyle = lipgloss.NewStyle().
					Background(accentColor).
					Foreground(lipgloss.Color("255")).
					Bold(true).
					Padding(0, 1)

	footerModifierStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240")).
				Italic(true)

	modalStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("235"))
)
