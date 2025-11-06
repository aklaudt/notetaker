package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"notetaker/notes"
)

// SaveNoteMsg is sent when a note should be saved
type SaveNoteMsg struct {
	Content string
	Time    time.Time
}

// saveCaptureNote saves the current note content
func (m *Model) saveCaptureNote() tea.Cmd {
	content := m.captureInput.Value()
	if content == "" {
		m.err = fmt.Errorf("cannot save empty note")
		return nil
	}

	return func() tea.Msg {
		return SaveNoteMsg{
			Content: content,
			Time:    time.Now(),
		}
	}
}

// handleSaveNote handles the SaveNoteMsg and writes to disk
func (m *Model) handleSaveNote(msg SaveNoteMsg) {
	// Extract tags from content
	tags := notes.ExtractTags(msg.Content)

	// Save to file
	if err := notes.SaveNote(msg.Content, tags, msg.Time); err != nil {
		m.err = err
		return
	}

	// Clear error and reset input
	m.err = nil
	m.captureInput.Reset()
}

// updateCaptureMode handles updates specific to capture mode
func (m *Model) updateCaptureMode(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case SaveNoteMsg:
		m.handleSaveNote(msg)
		return nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+s", "esc":
			return m.saveCaptureNote()
		}
	}

	return nil
}
