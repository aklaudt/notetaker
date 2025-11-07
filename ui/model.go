package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	"notetaker/notes"
)

// Model is the main bubbletea model
type Model struct {
	mode Mode

	// Capture mode fields
	captureInput textarea.Model

	// Query mode fields
	queryInput       textinput.Model
	allNotes         []notes.Note  // All notes loaded from disk
	allTagsSorted    []string      // Cached sorted list of all tags
	results          []notes.Note  // Filtered results for display
	viewport         viewport.Model
	cursor           int
	autocompleteTags []string      // Available tags for autocomplete
	autocompleteIdx  int           // Selected tag in autocomplete

	// Common
	width  int
	height int
	err    error
}

// Mode represents the application mode
type Mode int

const (
	CaptureModeType Mode = iota
	QueryModeType
)

// NewModel creates a new Model instance
func NewModel() Model {
	// Initialize capture input with fixed size for centered box
	ti := textarea.New()
	ti.Placeholder = "Type your note here...\nAdd tags with #tagname"
	ti.Focus()
	ti.SetWidth(60)
	ti.SetHeight(6)
	ti.ShowLineNumbers = false

	// Initialize query input
	qi := textinput.New()
	qi.Placeholder = "Enter tag to search..."

	// Initialize viewport
	vp := viewport.New(80, 20)

	return Model{
		mode:         CaptureModeType,
		captureInput: ti,
		queryInput:   qi,
		viewport:     vp,
		cursor:       0,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle messages that apply globally
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Set fixed size for capture input (for centered box)
		m.captureInput.SetWidth(60)
		m.captureInput.SetHeight(6)
		m.viewport.Width = m.width - 4
		m.viewport.Height = m.height - 8
		m.queryInput.Width = m.width - 10
		return m, tea.Batch(cmds...)

	case LoadNotesMsg:
		if m.mode == QueryModeType {
			m.handleLoadNotes(msg)
		}
		return m, tea.Batch(cmds...)

	case SaveNoteMsg:
		if m.mode == CaptureModeType {
			m.handleSaveNote(msg)
		}
		return m, tea.Batch(cmds...)

	case SearchResultMsg:
		if m.mode == QueryModeType {
			if msg.Err != nil {
				m.err = msg.Err
			} else {
				m.results = msg.Notes
				m.err = nil
				m.cursor = 0
			}
		}
		return m, tea.Batch(cmds...)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "ctrl+q":
			return m, tea.Quit

		case "/":
			// Open search mode
			if m.mode == CaptureModeType {
				m.mode = QueryModeType
				m.queryInput.Focus()
				m.queryInput.SetValue("")
				m.captureInput.Blur()
				// Load all notes first
				cmds = append(cmds, m.loadAllNotes())
				// Return early to prevent "/" from being added to input
				return m, tea.Batch(cmds...)
			}

		case "esc":
			// Switch back to capture mode
			if m.mode == QueryModeType {
				m.mode = CaptureModeType
				m.captureInput.Focus()
				m.queryInput.Blur()
				m.queryInput.SetValue("")
				m.allNotes = nil
				m.allTagsSorted = nil
				m.results = nil
				m.cursor = 0
				// Return early to prevent further processing
				return m, tea.Batch(cmds...)
			}
		}
	}

	// Route updates to mode-specific handlers
	switch m.mode {
	case CaptureModeType:
		var cmd tea.Cmd
		m.captureInput, cmd = m.captureInput.Update(msg)
		cmds = append(cmds, cmd)

		// Handle capture mode specific logic
		if captureCmd := m.updateCaptureMode(msg); captureCmd != nil {
			cmds = append(cmds, captureCmd)
		}

	case QueryModeType:
		// Track previous query value
		previousQuery := m.queryInput.Value()

		// Check if autocomplete should be active based on query
		shouldShowAutocomplete := strings.Contains(previousQuery, "#") &&
			!strings.HasSuffix(previousQuery, " ")

		// Handle autocomplete selection BEFORE passing to textinput
		// This prevents textinput from consuming the enter/tab keys
		if keyMsg, ok := msg.(tea.KeyMsg); ok && shouldShowAutocomplete {
			// Update autocomplete state if needed
			if len(m.autocompleteTags) == 0 {
				m.getTagAutocomplete(previousQuery)
			}

			// Only handle keys if we actually have suggestions
			if len(m.autocompleteTags) > 0 {
				switch keyMsg.String() {
				case "tab", "enter":
					// Select the current autocomplete tag
					m.selectAutocompleteTag()
					// Don't pass this message to textinput
					return m, tea.Batch(cmds...)
				case "up", "down":
					// Navigate autocomplete
					if queryCmd := m.updateQueryMode(msg); queryCmd != nil {
						cmds = append(cmds, queryCmd)
					}
					// Don't pass this message to textinput
					return m, tea.Batch(cmds...)
				}
			}
		}

		var cmd tea.Cmd
		m.queryInput, cmd = m.queryInput.Update(msg)
		cmds = append(cmds, cmd)

		// If query value changed, filter results
		if m.queryInput.Value() != previousQuery {
			m.onQueryInputChange()
		}

		// Handle query mode specific logic
		if queryCmd := m.updateQueryMode(msg); queryCmd != nil {
			cmds = append(cmds, queryCmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the UI
func (m Model) View() string {
	switch m.mode {
	case CaptureModeType:
		return m.RenderCaptureModeUI()
	case QueryModeType:
		return m.RenderQueryModeUI()
	default:
		return "Unknown mode"
	}
}

// viewCaptureMode renders the capture mode UI
func (m Model) viewCaptureMode() string {
	title := FormatTitle("Quick Note")
	help := "ctrl+s:save  /:search  ctrl+q:quit"
	status := fmt.Sprintf("\n%s\n", FormatStatusBar(help))

	if m.err != nil {
		status = fmt.Sprintf("\n%s\n", FormatError(m.err.Error()))
	}

	inputView := m.captureInput.View()
	content := fmt.Sprintf("%s\n%s", title, inputView)

	return fmt.Sprintf("%s%s", content, status)
}

// viewQueryMode renders the query mode UI
func (m Model) viewQueryMode() string {
	title := FormatTitle("Search by Tag")
	help := "esc:back  ↑↓:navigate  ctrl+q:quit"
	status := fmt.Sprintf("\n%s\n", FormatStatusBar(help))

	if m.err != nil {
		status = fmt.Sprintf("\n%s\n", FormatError(m.err.Error()))
	}

	// Format results
	resultsView := ""
	if len(m.results) == 0 {
		resultsView = "No notes found\n"
	} else {
		for i, note := range m.results {
			preview := note.Content
			if len(preview) > 50 {
				preview = preview[:50] + "..."
			}
			timestamp := note.Timestamp.Format("2006-01-02 15:04")
			resultsView += FormatResultItem(timestamp, preview, i == m.cursor) + "\n"
		}
	}

	content := fmt.Sprintf("%s\nTag: %s\n\n%s", title, m.queryInput.View(), resultsView)

	return fmt.Sprintf("%s%s", content, status)
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
