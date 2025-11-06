package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// Colors and styling
var (
	// Color palette
	accentColor   = lipgloss.Color("212")
	borderColor   = lipgloss.Color("240")
	focusedColor  = lipgloss.Color("205")
	successColor  = lipgloss.Color("42")
	errorColor    = lipgloss.Color("196")
	mutedColor    = lipgloss.Color("240")
	textColor     = lipgloss.Color("255")
	secondaryText = lipgloss.Color("250")

	// Styles
	titleStyle = lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true).
		Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
		Foreground(mutedColor).
		Italic(true).
		Padding(1, 0)

	borderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(1, 2)

	focusedBorderStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(focusedColor).
		Padding(1, 2)

	errorStyle = lipgloss.NewStyle().
		Foreground(errorColor).
		Bold(true).
		Padding(0, 1)

	successMessageStyle = lipgloss.NewStyle().
		Foreground(successColor).
		Padding(1, 1)

	// Query results
	resultItemStyle = lipgloss.NewStyle().
		Foreground(textColor).
		Padding(0, 1)

	resultItemSelectedStyle = lipgloss.NewStyle().
		Foreground(textColor).
		Background(focusedColor).
		Padding(0, 1)

	resultTimestampStyle = lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true)

	resultPreviewStyle = lipgloss.NewStyle().
		Foreground(secondaryText)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
		Padding(0, 1).
		Foreground(mutedColor)

	statusKeyStyle = lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true)

	statusValueStyle = lipgloss.NewStyle().
		Foreground(secondaryText)
)

// FormatStatusBar formats the status bar with keybindings
func FormatStatusBar(keys string) string {
	return helpStyle.Render(keys)
}

// FormatTitle formats a title string
func FormatTitle(title string) string {
	return titleStyle.Render(title)
}

// FormatError formats an error message
func FormatError(errMsg string) string {
	return errorStyle.Render("✘ Error: " + errMsg)
}

// FormatSuccess formats a success message
func FormatSuccess(msg string) string {
	return successMessageStyle.Render("✓ " + msg)
}

// FormatResultItem formats a single result item in query mode
func FormatResultItem(timestamp, content string, selected bool) string {
	if selected {
		return resultItemSelectedStyle.Render("> " + resultTimestampStyle.Render(timestamp) + " - " + resultPreviewStyle.Render(content))
	}
	return resultItemStyle.Render("  " + resultTimestampStyle.Render(timestamp) + " - " + resultPreviewStyle.Render(content))
}

// FormatBorder wraps content in a styled border
func FormatBorder(content string, focused bool) string {
	if focused {
		return focusedBorderStyle.Render(content)
	}
	return borderStyle.Render(content)
}
