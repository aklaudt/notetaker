package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"notetaker/notes"
)

// RenderCaptureModeUI renders the full capture mode interface
func (m *Model) RenderCaptureModeUI() string {
	if m.width == 0 || m.height == 0 {
		// Fallback to basic rendering if dimensions not set
		return m.viewCaptureMode()
	}

	// Build the UI components
	title := renderCaptureTitle()
	editor := m.captureInput.View()
	footer := renderCaptureFooter(m.err)

	// Arrange components vertically
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		editor,
		"",
		footer,
	)

	// Wrap in a pretty border box with thick rounded border
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("105")).
		Padding(2, 3).
		Width(70)

	boxedContent := boxStyle.Render(content)

	// Center the box in the terminal
	centeredBox := lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		boxedContent,
	)

	return centeredBox
}

// RenderQueryModeUI renders the full query mode interface
func (m *Model) RenderQueryModeUI() string {
	if m.width == 0 || m.height == 0 {
		// Fallback to basic rendering if dimensions not set
		return m.viewQueryMode()
	}

	// Build UI components
	title := renderQueryTitle()
	searchBox := renderSearchBox(m.queryInput.View())

	// Get tag autocomplete suggestions if user is typing a tag
	searchText := m.queryInput.Value()
	var autocompleteUI string
	if strings.Contains(searchText, "#") {
		autocomplete := m.getTagAutocomplete(searchText)
		if len(autocomplete) > 0 {
			autocompleteUI = renderTagAutocomplete(autocomplete, m.autocompleteIdx, 5)
		}
	}

	results := renderNotesResultsList(m.results, m.cursor, getContentHeight(m.height)-6)
	footer := renderQueryFooter(m.err)

	// Arrange components
	var components []string
	components = append(components, title, searchBox)
	if autocompleteUI != "" {
		components = append(components, autocompleteUI)
	}
	components = append(components, results, footer)

	container := lipgloss.JoinVertical(
		lipgloss.Top,
		components...,
	)

	// Add padding
	paddedContainer := lipgloss.NewStyle().
		Padding(1, 2).
		Render(container)

	return paddedContainer
}

// renderCaptureTitle renders the capture mode title
func renderCaptureTitle() string {
	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("212")).
		Bold(true).
		Align(lipgloss.Center).
		Width(60).
		Render("✎ Quick Note")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true).
		Align(lipgloss.Center).
		Width(60).
		Render("Jot down your thoughts with tags")

	return lipgloss.JoinVertical(lipgloss.Left, title, subtitle)
}

// renderQueryTitle renders the query mode title
func renderQueryTitle() string {
	title := FormatTitle("🔍 Search by Tag")
	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true).
		Render("Find notes by tag name")
	return lipgloss.JoinVertical(lipgloss.Left, title, subtitle)
}

// renderSearchBox renders the search input box
func renderSearchBox(input string) string {
	label := lipgloss.NewStyle().
		Foreground(lipgloss.Color("212")).
		Bold(true).
		Render("Tag: ")
	return lipgloss.JoinHorizontal(lipgloss.Center, label, input)
}

// renderNotesResultsList renders the list of note search results
func renderNotesResultsList(results []notes.Note, cursor int, maxHeight int) string {
	if len(results) == 0 {
		emptyMsg := lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true).
			Render("No notes found")
		return emptyMsg
	}

	var resultLines []string
	for i, note := range results {
		if i >= maxHeight {
			break
		}

		timestamp := note.Timestamp.Format("2006-01-02 15:04")
		preview := note.Content
		if len(preview) > 50 {
			preview = preview[:50] + "..."
		}
		selected := i == cursor

		line := FormatResultItem(timestamp, preview, selected)
		resultLines = append(resultLines, line)
	}

	if len(resultLines) == 0 {
		return ""
	}

	return lipgloss.JoinVertical(lipgloss.Left, resultLines...)
}

// renderCaptureFooter renders the footer for capture mode
func renderCaptureFooter(err error) string {
	if err != nil {
		errorMsg := lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true).
			Align(lipgloss.Center).
			Width(60).
			Render("✘ Error: " + err.Error())
		return errorMsg
	}

	help := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Align(lipgloss.Center).
		Width(60).
		Render("ctrl+s or esc: save  /: search  ctrl+q: quit")
	return help
}

// renderQueryFooter renders the footer for query mode
func renderQueryFooter(err error) string {
	if err != nil {
		return FormatError(err.Error())
	}

	help := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render("esc:back  ↑↓:navigate  ctrl+q:quit")
	return help
}

// getContentWidth returns the available content width
func getContentWidth(fullWidth int) int {
	if fullWidth < 20 {
		return fullWidth - 2
	}
	return fullWidth - 4
}

// getContentHeight returns the available content height
func getContentHeight(fullHeight int) int {
	if fullHeight < 10 {
		return fullHeight - 4
	}
	return fullHeight - 8
}

// HelpMenu renders the help menu
func HelpMenu() string {
	title := FormatTitle("Help")

	sections := []struct {
		heading string
		items   []string
	}{
		{
			heading: "Capture Mode",
			items: []string{
				"ctrl+s or esc  - Save note",
				"/              - Switch to search mode",
				"ctrl+q or ctrl+c - Quit",
			},
		},
		{
			heading: "Search Mode",
			items: []string{
				"Type           - Filter by tag",
				"↑ or k         - Previous result",
				"↓ or j         - Next result",
				"esc            - Return to capture mode",
				"ctrl+q or ctrl+c - Quit",
			},
		},
		{
			heading: "Tag Format",
			items: []string{
				"#tagname       - Inline tags in notes",
				"Alphanumeric and underscores allowed",
				"Case-sensitive",
			},
		},
	}

	var content []string
	content = append(content, title, "")

	for _, section := range sections {
		heading := lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true).
			Render(section.heading)
		content = append(content, heading)

		for _, item := range section.items {
			content = append(content, "  "+item)
		}
		content = append(content, "")
	}

	return lipgloss.JoinVertical(lipgloss.Left, content...)
}

// TruncateText truncates text to a maximum length with ellipsis
func TruncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	if maxLen < 3 {
		return "..."
	}
	return text[:maxLen-3] + "..."
}

// SeparatorLine renders a horizontal separator line
func SeparatorLine(width int, char string) string {
	if len(char) == 0 {
		char = "─"
	}
	return strings.Repeat(char, width)
}

// renderTagAutocomplete renders a dropdown menu for tag suggestions
func renderTagAutocomplete(tags []string, selectedIdx int, maxItems int) string {
	if len(tags) == 0 {
		return ""
	}

	// Limit to maxItems
	displayTags := tags
	displayIndices := make([]int, len(tags))
	for i := range displayIndices {
		displayIndices[i] = i
	}

	if len(tags) > maxItems {
		displayTags = tags[:maxItems]
		displayIndices = displayIndices[:maxItems]
	}

	// Style the autocomplete dropdown
	unselectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Background(lipgloss.Color("235")).
		Padding(0, 1)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255")).
		Background(lipgloss.Color("63")).
		Padding(0, 1)

	var items []string
	for i, tag := range displayTags {
		// Highlight selected tag
		if displayIndices[i] == selectedIdx {
			items = append(items, selectedStyle.Render("➜ #"+tag))
		} else {
			items = append(items, unselectedStyle.Render("  #"+tag))
		}
	}

	// Add indicator if there are more tags
	if len(tags) > maxItems {
		items = append(items, unselectedStyle.Render("  ... and "+(fmt.Sprintf("%d", len(tags)-maxItems))+" more"))
	}

	// Add instructions
	instructions := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true).
		Render("(↑↓ navigate, tab/enter to select)")

	dropdown := lipgloss.JoinVertical(lipgloss.Left, items...)
	dropdown = lipgloss.JoinVertical(lipgloss.Left, dropdown, instructions)

	// Add border
	bordered := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 0).
		Render(dropdown)

	return bordered
}
