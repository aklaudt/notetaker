package ui

import (
	"fmt"
	"os"
	"os/exec"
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
		m.allTagsSorted = nil
		m.results = nil
		return
	}

	// Cache all notes
	m.allNotes = msg.Notes
	// Cache sorted tag list once to avoid recomputing on every keystroke
	m.allTagsSorted = notes.GetAllTags(msg.Notes)
	m.err = nil
	m.cursor = 0

	// Don't filter yet - just show message that fzf will open
	// The launchFzfSearch will be called after this returns
}

// extractTags extracts all complete tags from a query string
func extractTags(query string) []string {
	words := strings.Fields(query)
	var tags []string
	for _, word := range words {
		if strings.HasPrefix(word, "#") {
			tag := strings.TrimPrefix(word, "#")
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}
	return tags
}

// extractNonTagContent extracts non-tag content from a query
func extractNonTagContent(query string) string {
	words := strings.Fields(query)
	var nonTags []string
	for _, word := range words {
		if !strings.HasPrefix(word, "#") {
			nonTags = append(nonTags, word)
		}
	}
	return strings.Join(nonTags, " ")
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
		// Extract tags and content from query
		tags := extractTags(query)
		content := extractNonTagContent(query)

		// Start with all notes
		results := m.allNotes

		// Filter by tags if any complete tags exist
		if len(tags) > 0 {
			results = notes.FilterByMultipleTags(results, tags)
		}

		// Further filter by content if any non-tag text exists
		if content != "" {
			results = notes.FilterByContent(results, content)
		}

		m.results = results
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

	// Split by spaces to find the last word being typed
	words := strings.Fields(prefix)
	if len(words) == 0 {
		// Handle case where prefix is just whitespace
		m.autocompleteTags = nil
		m.autocompleteIdx = 0
		return nil
	}

	// Check if we're in the middle of typing (no trailing space)
	// If prefix ends with space, don't autocomplete until they start typing again
	if len(prefix) > 0 && prefix[len(prefix)-1] == ' ' {
		m.autocompleteTags = nil
		m.autocompleteIdx = 0
		return nil
	}

	// Get the last word - this is what the user is currently typing
	lastWord := words[len(words)-1]

	// Check if the last word is a tag (starts with #)
	if !strings.HasPrefix(lastWord, "#") {
		m.autocompleteTags = nil
		m.autocompleteIdx = 0
		return nil
	}

	// Extract the partial tag (everything after the #)
	partial := strings.TrimPrefix(lastWord, "#")

	var matches []string
	if partial == "" {
		// Return all tags if nothing typed after #
		matches = m.allTagsSorted
	} else {
		// Return tags that match the partial (already sorted from cache)
		for _, tag := range m.allTagsSorted {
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

	// Split by spaces to get individual words
	words := strings.Fields(currentValue)
	if len(words) == 0 {
		// If empty, just add the tag
		m.queryInput.SetValue("#" + selectedTag + " ")
	} else {
		// Replace the last word (the partial tag) with the completed tag
		words[len(words)-1] = "#" + selectedTag
		// Join back with spaces and add trailing space for next input
		newValue := strings.Join(words, " ") + " "
		m.queryInput.SetValue(newValue)
	}

	// Move cursor to the end of the input
	m.queryInput.CursorEnd()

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

			case "enter":
				// Open selected note in Neovim
				if len(m.results) > 0 && m.cursor < len(m.results) {
					selectedNote := m.results[m.cursor]
					return m.openNoteInNeovim(selectedNote)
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

// openNoteInNeovim opens the selected note in Neovim using a tmux popup
func (m *Model) openNoteInNeovim(note notes.Note) tea.Cmd {
	return func() tea.Msg {
		// Check if file path is set
		if note.FilePath == "" {
			return nil
		}

		// Check if we're running in tmux
		if os.Getenv("TMUX") == "" {
			// Not in tmux, fall back to direct nvim (will take over terminal)
			return m.openNoteInNeovimDirect(note)()
		}

		// Build neovim command: nvim +<line> <file>
		nvimCmd := "nvim"
		if note.LineNum > 0 {
			nvimCmd = fmt.Sprintf("nvim +%d '%s'", note.LineNum, note.FilePath)
		} else {
			nvimCmd = fmt.Sprintf("nvim '%s'", note.FilePath)
		}

		// Use tmux popup to show neovim in a floating window
		// -E: close popup when command exits
		// -w 90%: width 90% of terminal
		// -h 90%: height 90% of terminal
		cmd := exec.Command("tmux", "display-popup", "-E", "-w", "90%", "-h", "90%", nvimCmd)

		// Run tmux popup (non-blocking for the main app)
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error opening tmux popup: %v\n", err)
		}

		// Return nil to keep the app running
		return nil
	}
}

// openNoteInNeovimDirect opens the note directly in nvim (fallback for non-tmux)
func (m *Model) openNoteInNeovimDirect(note notes.Note) tea.Cmd {
	return func() tea.Msg {
		// Build neovim command: nvim +<line> <file>
		args := []string{}
		if note.LineNum > 0 {
			args = append(args, fmt.Sprintf("+%d", note.LineNum))
		}
		args = append(args, note.FilePath)

		// Create the command
		cmd := exec.Command("nvim", args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		// Run neovim (this will take over the terminal)
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error opening nvim: %v\n", err)
		}

		// After neovim exits, quit the application
		return tea.Quit()
	}
}

