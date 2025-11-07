package notes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// setupTestEnv creates a temporary directory and config for testing
// Returns the test dir, original working directory, and cleanup function
func setupTestEnv(t *testing.T) (testDir string, cleanup func()) {
	t.Helper()

	// Save original working directory
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

	// Create temporary directory for test
	tmpDir, err := os.MkdirTemp("", "notetaker-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create notes subdirectory
	notesDir := filepath.Join(tmpDir, "notes")
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create notes dir: %v", err)
	}

	// Change to temp directory
	if err := os.Chdir(tmpDir); err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to change directory: %v", err)
	}

	// Create config file
	configContent := fmt.Sprintf("notes_path = %q\n", notesDir)
	if err := os.WriteFile(".notekeeper.toml", []byte(configContent), 0644); err != nil {
		os.Chdir(origDir)
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create config file: %v", err)
	}

	cleanup = func() {
		os.Chdir(origDir)
		if err := os.RemoveAll(tmpDir); err != nil {
			t.Errorf("Failed to cleanup test dir: %v", err)
		}
	}

	return notesDir, cleanup
}

// TestSaveNote tests the SaveNote function
func TestSaveNote(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		tags      []string
		timestamp time.Time
		wantErr   bool
	}{
		{
			name:      "save simple note",
			content:   "This is a test note",
			tags:      []string{"test"},
			timestamp: time.Date(2025, 11, 7, 10, 30, 0, 0, time.UTC),
			wantErr:   false,
		},
		{
			name:      "save note with multiple lines",
			content:   "Line 1\nLine 2\nLine 3",
			tags:      []string{"multiline", "test"},
			timestamp: time.Date(2025, 11, 7, 14, 15, 0, 0, time.UTC),
			wantErr:   false,
		},
		{
			name:      "save note with special characters",
			content:   "Special chars: !@#$%^&*()",
			tags:      []string{},
			timestamp: time.Date(2025, 11, 8, 9, 0, 0, 0, time.UTC),
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test environment
			notesDir, cleanup := setupTestEnv(t)
			defer cleanup()

			// Save the note
			err := SaveNote(tt.content, tt.tags, tt.timestamp)
			if (err != nil) != tt.wantErr {
				t.Errorf("SaveNote() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// If we expected an error, we're done
			if tt.wantErr {
				return
			}

			// Verify the file was created
			expectedFile := filepath.Join(notesDir, tt.timestamp.Format("2006-01.md"))
			if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
				t.Errorf("Expected file %s was not created", expectedFile)
				return
			}

			// Read the file and verify content
			data, err := os.ReadFile(expectedFile)
			if err != nil {
				t.Fatalf("Failed to read notes file: %v", err)
			}

			content := string(data)

			// Check for month heading
			expectedMonthHeading := tt.timestamp.Format("January 2006")
			if !strings.Contains(content, expectedMonthHeading) {
				t.Errorf("File missing month heading. Expected to contain: %s\nGot:\n%s", expectedMonthHeading, content)
			}

			// Check for date heading
			expectedDateHeading := tt.timestamp.Format("## 2006-01-02")
			if !strings.Contains(content, expectedDateHeading) {
				t.Errorf("File missing date heading. Expected to contain: %s\nGot:\n%s", expectedDateHeading, content)
			}

			// Check for time heading
			expectedTimeHeading := tt.timestamp.Format("### 15:04")
			if !strings.Contains(content, expectedTimeHeading) {
				t.Errorf("File missing time heading. Expected to contain: %s\nGot:\n%s", expectedTimeHeading, content)
			}

			// Check for note content
			if !strings.Contains(content, tt.content) {
				t.Errorf("File missing note content. Expected to contain: %s\nGot:\n%s", tt.content, content)
			}
		})
	}
}

// TestSaveMultipleNotes tests saving multiple notes to the same file
func TestSaveMultipleNotes(t *testing.T) {
	notesDir, cleanup := setupTestEnv(t)
	defer cleanup()

	timestamp1 := time.Date(2025, 11, 7, 10, 30, 0, 0, time.UTC)
	timestamp2 := time.Date(2025, 11, 7, 14, 15, 0, 0, time.UTC)

	// Save first note
	if err := SaveNote("First note", []string{"test"}, timestamp1); err != nil {
		t.Fatalf("Failed to save first note: %v", err)
	}

	// Save second note (same day)
	if err := SaveNote("Second note", []string{"test"}, timestamp2); err != nil {
		t.Fatalf("Failed to save second note: %v", err)
	}

	// Read the file
	notesFile := filepath.Join(notesDir, timestamp1.Format("2006-01.md"))
	data, err := os.ReadFile(notesFile)
	if err != nil {
		t.Fatalf("Failed to read notes file: %v", err)
	}

	content := string(data)

	// Verify both notes are present
	if !strings.Contains(content, "First note") {
		t.Error("First note not found in file")
	}
	if !strings.Contains(content, "Second note") {
		t.Error("Second note not found in file")
	}

	// Verify both time headings are present
	if !strings.Contains(content, "### 10:30") {
		t.Error("First time heading not found")
	}
	if !strings.Contains(content, "### 14:15") {
		t.Error("Second time heading not found")
	}
}

// TestLoadNotesFromFile tests loading notes from a markdown file
func TestLoadNotesFromFile(t *testing.T) {
	// Create a test file with known content
	tmpDir, err := os.MkdirTemp("", "notetaker-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	testFile := filepath.Join(tmpDir, "test-notes.md")
	testContent := `# November 2025

## 2025-11-07

### 10:30

First note with #test tag

### 14:15

Second note with #golang and #testing tags
This one has multiple lines.

## 2025-11-08

### 09:00

Third note from different day
`

	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Load notes from file
	notes, err := LoadNotesFromFile(testFile)
	if err != nil {
		t.Fatalf("LoadNotesFromFile() error = %v", err)
	}

	// Verify we got 3 notes
	if len(notes) != 3 {
		t.Errorf("Expected 3 notes, got %d", len(notes))
	}

	// Verify first note
	if len(notes) > 0 {
		note := notes[0]
		if !strings.Contains(note.Content, "First note") {
			t.Errorf("First note content incorrect. Got: %s", note.Content)
		}
		expectedTime := time.Date(2025, 11, 7, 10, 30, 0, 0, time.UTC)
		if !note.Timestamp.Equal(expectedTime) {
			t.Errorf("First note timestamp incorrect. Expected %v, got %v", expectedTime, note.Timestamp)
		}
		if len(note.Tags) == 0 || note.Tags[0] != "test" {
			t.Errorf("First note tags incorrect. Got: %v", note.Tags)
		}
	}

	// Verify second note
	if len(notes) > 1 {
		note := notes[1]
		if !strings.Contains(note.Content, "Second note") {
			t.Errorf("Second note content incorrect. Got: %s", note.Content)
		}
		if !strings.Contains(note.Content, "multiple lines") {
			t.Errorf("Second note should contain multiple lines. Got: %s", note.Content)
		}
	}

	// Verify third note
	if len(notes) > 2 {
		note := notes[2]
		expectedTime := time.Date(2025, 11, 8, 9, 0, 0, 0, time.UTC)
		if !note.Timestamp.Equal(expectedTime) {
			t.Errorf("Third note timestamp incorrect. Expected %v, got %v", expectedTime, note.Timestamp)
		}
	}
}

// TestFilterNotesByTag tests tag filtering functionality
func TestFilterNotesByTag(t *testing.T) {
	notes := []Note{
		{
			Content:   "Note with #golang tag",
			Tags:      []string{"golang"},
			Timestamp: time.Now(),
		},
		{
			Content:   "Note with #testing tag",
			Tags:      []string{"testing"},
			Timestamp: time.Now(),
		},
		{
			Content:   "Note with both #golang and #testing",
			Tags:      []string{"golang", "testing"},
			Timestamp: time.Now(),
		},
		{
			Content:   "Note with no tags",
			Tags:      []string{},
			Timestamp: time.Now(),
		},
	}

	tests := []struct {
		name     string
		tag      string
		wantLen  int
	}{
		{
			name:    "filter by golang tag",
			tag:     "golang",
			wantLen: 2,
		},
		{
			name:    "filter by testing tag",
			tag:     "testing",
			wantLen: 2,
		},
		{
			name:    "filter by non-existent tag",
			tag:     "nonexistent",
			wantLen: 0,
		},
		{
			name:    "empty tag returns all notes",
			tag:     "",
			wantLen: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := FilterNotesByTag(notes, tt.tag)
			if len(filtered) != tt.wantLen {
				t.Errorf("FilterNotesByTag() returned %d notes, want %d", len(filtered), tt.wantLen)
			}
		})
	}
}

// TestSortNotesByTimestamp tests note sorting
func TestSortNotesByTimestamp(t *testing.T) {
	notes := []Note{
		{Content: "Third", Timestamp: time.Date(2025, 11, 7, 15, 0, 0, 0, time.UTC)},
		{Content: "First", Timestamp: time.Date(2025, 11, 7, 10, 0, 0, 0, time.UTC)},
		{Content: "Second", Timestamp: time.Date(2025, 11, 7, 12, 0, 0, 0, time.UTC)},
	}

	// Test descending sort (newest first)
	sortNotesByTimestamp(notes, true)
	if !strings.Contains(notes[0].Content, "Third") {
		t.Error("Descending sort failed: expected Third to be first")
	}
	if !strings.Contains(notes[2].Content, "First") {
		t.Error("Descending sort failed: expected First to be last")
	}

	// Test ascending sort (oldest first)
	sortNotesByTimestamp(notes, false)
	if !strings.Contains(notes[0].Content, "First") {
		t.Error("Ascending sort failed: expected First to be first")
	}
	if !strings.Contains(notes[2].Content, "Third") {
		t.Error("Ascending sort failed: expected Third to be last")
	}
}
