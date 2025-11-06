package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"notetaker/notes"
)

// LoadNotesMsg is sent when notes should be loaded
type LoadNotesMsg struct {
	Notes []notes.Note
	Err   error
}

// loadAllNotes loads all notes from disk
func (m *Model) loadAllNotes() tea.Cmd {
	return func() tea.Msg {
		allNotes, err := notes.LoadAllNotes()
		return LoadNotesMsg{
			Notes: allNotes,
			Err:   err,
		}
	}
}

// handleLoadNotes handles the LoadNotesMsg
func (m *Model) handleLoadNotes(msg LoadNotesMsg) {
	if msg.Err != nil {
		m.err = msg.Err
		return
	}

	m.results = msg.Notes
	m.err = nil
	m.cursor = 0
}

// filterResults filters the results based on the current query input
func (m *Model) filterResults() {
	query := m.queryInput.Value()

	// Load all notes and filter by tag
	allNotes, err := notes.LoadAllNotes()
	if err != nil {
		m.err = err
		m.results = nil
		return
	}

	if query == "" {
		m.results = allNotes
	} else {
		m.results = notes.FilterNotesByTag(allNotes, query)
	}

	m.err = nil
	m.cursor = 0
}

// updateQueryMode handles updates specific to query mode
func (m *Model) updateQueryMode(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case LoadNotesMsg:
		m.handleLoadNotes(msg)
		return nil

	case tea.KeyMsg:
		// Query input will handle most key presses
		// We just need to filter results when the input changes
		switch msg.String() {
		case "up", "k":
			if len(m.results) > 0 {
				if m.cursor > 0 {
					m.cursor--
				}
			}
			return nil

		case "down", "j":
			if len(m.results) > 0 {
				if m.cursor < len(m.results)-1 {
					m.cursor++
				}
			}
			return nil
		}
	}

	return nil
}

// onQueryInputChange is called when the query input value changes
func (m *Model) onQueryInputChange() {
	m.filterResults()
}
