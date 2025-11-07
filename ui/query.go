package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"notetaker/notes"
)

// SearchResultMsg contains results from fzf search
type SearchResultMsg struct {
	Notes []notes.Note
	Err   error
}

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
		m.allNotes = nil
		m.results = nil
		return
	}

	// Cache all notes
	m.allNotes = msg.Notes
	m.err = nil
	m.cursor = 0

	// Don't filter yet - just show message that fzf will open
	// The launchFzfSearch will be called after this returns
}

// filterResultsFromCache filters results from the cached allNotes
func (m *Model) filterResultsFromCache() {
	query := m.queryInput.Value()

	if len(m.allNotes) == 0 {
		m.results = nil
		return
	}

	if query == "" {
		// No filter, show all notes
		m.results = m.allNotes
	} else {
		// Check if user is typing a tag (starts with #)
		if strings.Contains(query, "#") {
			// Extract tag from query (everything after #)
			parts := strings.Split(query, "#")
			if len(parts) > 1 {
				tagQuery := parts[len(parts)-1]
				tagQuery = strings.TrimSpace(tagQuery)
				// Filter by tag
				m.results = notes.FilterByTag(m.allNotes, tagQuery)
			} else {
				m.results = m.allNotes
			}
		} else {
			// Use exact substring match to filter by content
			m.results = notes.FilterByContent(m.allNotes, query)
		}
	}

	m.cursor = 0
}

// getTagAutocomplete returns matching tags based on partial input
func (m *Model) getTagAutocomplete(prefix string) []string {
	if !strings.Contains(prefix, "#") {
		m.autocompleteTags = nil
		m.autocompleteIdx = 0
		return nil
	}

	// Extract the partial tag after the last #
	parts := strings.Split(prefix, "#")
	partial := parts[len(parts)-1] // Don't trim - we want to detect trailing space

	// If there's a space after the #tag, don't show autocomplete
	if strings.Contains(partial, " ") {
		m.autocompleteTags = nil
		m.autocompleteIdx = 0
		return nil
	}

	partial = strings.TrimSpace(partial)

	var matches []string
	if partial == "" {
		// Return all tags if nothing typed after #
		matches = notes.GetAllTags(m.allNotes)
	} else {
		// Return tags that match the partial
		allTags := notes.GetAllTags(m.allNotes)
		for _, tag := range allTags {
			if strings.HasPrefix(strings.ToLower(tag), strings.ToLower(partial)) {
				matches = append(matches, tag)
			}
		}
	}

	m.autocompleteTags = matches
	m.autocompleteIdx = 0 // Reset selection to first tag
	return matches
}

// selectAutocompleteTag selects the current autocomplete tag and updates the query
func (m *Model) selectAutocompleteTag() {
	if len(m.autocompleteTags) == 0 || m.autocompleteIdx >= len(m.autocompleteTags) {
		return
	}

	selectedTag := m.autocompleteTags[m.autocompleteIdx]
	currentValue := m.queryInput.Value()

	// Replace the partial tag with the selected one and add a space
	if strings.Contains(currentValue, "#") {
		parts := strings.Split(currentValue, "#")
		// Keep everything before the last #, then add the selected tag with space
		beforeTag := strings.Join(parts[:len(parts)-1], "#")
		var newValue string
		if beforeTag != "" {
			newValue = beforeTag + "#" + selectedTag + " "
		} else {
			newValue = "#" + selectedTag + " "
		}
		m.queryInput.SetValue(newValue)
	}

	// Trigger filtering with the new value
	m.filterResultsFromCache()

	// Clear autocomplete AFTER filtering to prevent re-triggering
	m.autocompleteTags = nil
	m.autocompleteIdx = 0
}

// updateQueryMode handles updates specific to query mode
func (m *Model) updateQueryMode(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case LoadNotesMsg:
		m.handleLoadNotes(msg)
		return nil

	case tea.KeyMsg:
		// Check if autocomplete is active
		if len(m.autocompleteTags) > 0 {
			switch msg.String() {
			case "up":
				// Navigate up in autocomplete
				if m.autocompleteIdx > 0 {
					m.autocompleteIdx--
				}
				return nil

			case "down":
				// Navigate down in autocomplete
				if m.autocompleteIdx < len(m.autocompleteTags)-1 {
					m.autocompleteIdx++
				}
				return nil
			}
		} else {
			// No autocomplete, handle result navigation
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
	}

	return nil
}

// onQueryInputChange is called when the query input value changes
func (m *Model) onQueryInputChange() {
	// Update autocomplete whenever query changes
	query := m.queryInput.Value()
	m.getTagAutocomplete(query)

	// Filter results
	m.filterResultsFromCache()
}

