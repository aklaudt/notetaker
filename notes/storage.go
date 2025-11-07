package notes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"notetaker/config"
)

// GetNotesDir returns the path to the notes directory from config
func GetNotesDir() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	notesDir := cfg.NotesPath

	// Create if it doesn't exist
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create notes directory: %w", err)
	}

	return notesDir, nil
}

// GetNotesFile returns the path to the monthly notes file for the given time
func GetNotesFile(t time.Time) (string, error) {
	notesDir, err := GetNotesDir()
	if err != nil {
		return "", err
	}

	filename := t.Format("2006-01.md")
	return filepath.Join(notesDir, filename), nil
}

// SaveNote saves a note to the appropriate monthly markdown file
func SaveNote(content string, tags []string, timestamp time.Time) error {
	notesFile, err := GetNotesFile(timestamp)
	if err != nil {
		return err
	}

	// Check if file exists
	fileExists := true
	_, err = os.Stat(notesFile)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to stat notes file: %w", err)
		}
		fileExists = false
	}

	// Prepare file content
	var fileContent string

	if !fileExists {
		// Create new file with month heading
		monthYear := timestamp.Format("January 2006")
		fileContent = fmt.Sprintf("# %s\n\n", monthYear)
	} else {
		// Read existing file
		data, err := os.ReadFile(notesFile)
		if err != nil {
			return fmt.Errorf("failed to read notes file: %w", err)
		}
		fileContent = string(data)
	}

	// Add date heading if not present
	dateHeading := timestamp.Format("## 2006-01-02")
	if !strings.Contains(fileContent, dateHeading) {
		fileContent += fmt.Sprintf("\n%s\n", dateHeading)
	}

	// Add timestamp and content
	timeHeading := timestamp.Format("### 15:04")
	noteEntry := fmt.Sprintf("\n%s\n\n%s\n", timeHeading, content)
	fileContent += noteEntry

	// Write file
	if err := os.WriteFile(notesFile, []byte(fileContent), 0644); err != nil {
		return fmt.Errorf("failed to write notes file: %w", err)
	}

	return nil
}

// LoadAllNotes loads all notes from the notes directory
func LoadAllNotes() ([]Note, error) {
	notesDir, err := GetNotesDir()
	if err != nil {
		return nil, err
	}

	var allNotes []Note

	// Read all markdown files in the directory
	entries, err := os.ReadDir(notesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read notes directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			filePath := filepath.Join(notesDir, entry.Name())
			notes, err := LoadNotesFromFile(filePath)
			if err != nil {
				// Log error but continue with other files
				fmt.Fprintf(os.Stderr, "Error loading %s: %v\n", filePath, err)
				continue
			}
			allNotes = append(allNotes, notes...)
		}
	}

	// Sort notes by timestamp (newest first)
	sortNotesByTimestamp(allNotes, true)

	return allNotes, nil
}

// LoadNotesFromFile loads notes from a specific markdown file
func LoadNotesFromFile(filepath string) ([]Note, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	content := string(data)
	var notes []Note

	lines := strings.Split(content, "\n")
	var currentDate string
	var currentTime string
	var currentTimeLineNum int
	var currentContent []string

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		// Check for date heading (## YYYY-MM-DD)
		if strings.HasPrefix(trimmed, "## ") && !strings.HasPrefix(trimmed, "### ") {
			// Save previous note if it exists
			if currentDate != "" && currentTime != "" && len(currentContent) > 0 {
				noteContent := strings.TrimSpace(strings.Join(currentContent, "\n"))
				if noteContent != "" {
					notes = append(notes, Note{
						Content:   noteContent,
						Tags:      ExtractTags(noteContent),
						Timestamp: parseTimestamp(currentDate, currentTime),
						FilePath:  filepath,
						LineNum:   currentTimeLineNum,
					})
				}
				currentContent = []string{}
			}

			// Extract new date
			dateStr := strings.TrimPrefix(trimmed, "## ")
			dateStr = strings.TrimSpace(dateStr)

			// Validate date format
			_, err := time.Parse("2006-01-02", dateStr)
			if err == nil {
				currentDate = dateStr
				currentTime = ""
			}

			// Check for time heading (### HH:MM)
		} else if strings.HasPrefix(trimmed, "### ") {
			// Save previous note if it exists
			if currentDate != "" && currentTime != "" && len(currentContent) > 0 {
				noteContent := strings.TrimSpace(strings.Join(currentContent, "\n"))
				if noteContent != "" {
					notes = append(notes, Note{
						Content:   noteContent,
						Tags:      ExtractTags(noteContent),
						Timestamp: parseTimestamp(currentDate, currentTime),
						FilePath:  filepath,
						LineNum:   currentTimeLineNum,
					})
				}
				currentContent = []string{}
			}

			// Extract new time
			timeStr := strings.TrimPrefix(trimmed, "### ")
			timeStr = strings.TrimSpace(timeStr)

			// Validate time format
			_, err := time.Parse("15:04", timeStr)
			if err == nil {
				currentTime = timeStr
				currentTimeLineNum = i + 1 // Line numbers are 1-indexed for editors
			}

			// Regular content line
		} else if currentDate != "" && currentTime != "" {
			currentContent = append(currentContent, line)
		}
	}

	// Save the last note if it exists
	if currentDate != "" && currentTime != "" && len(currentContent) > 0 {
		noteContent := strings.TrimSpace(strings.Join(currentContent, "\n"))
		if noteContent != "" {
			notes = append(notes, Note{
				Content:   noteContent,
				Tags:      ExtractTags(noteContent),
				Timestamp: parseTimestamp(currentDate, currentTime),
				FilePath:  filepath,
				LineNum:   currentTimeLineNum,
			})
		}
	}

	return notes, nil
}

// parseTimestamp parses date and time strings into a timestamp
func parseTimestamp(dateStr, timeStr string) time.Time {
	timestampStr := fmt.Sprintf("%s %s", dateStr, timeStr)
	timestamp, err := time.Parse("2006-01-02 15:04", timestampStr)
	if err != nil {
		// Return zero time if parsing fails
		return time.Time{}
	}
	return timestamp
}

// FilterNotesByTag returns notes that contain the specified tag
func FilterNotesByTag(notes []Note, tag string) []Note {
	if tag == "" {
		return notes
	}

	tag = strings.ToLower(tag)
	var filtered []Note

	for _, note := range notes {
		for _, noteTag := range note.Tags {
			if strings.ToLower(noteTag) == tag {
				filtered = append(filtered, note)
				break
			}
		}
	}

	return filtered
}

// sortNotesByTimestamp sorts notes by timestamp
// If descending is true, sorts newest first
func sortNotesByTimestamp(notes []Note, descending bool) {
	// Simple bubble sort for now
	for i := 0; i < len(notes); i++ {
		for j := i + 1; j < len(notes); j++ {
			if descending {
				if notes[j].Timestamp.After(notes[i].Timestamp) {
					notes[i], notes[j] = notes[j], notes[i]
				}
			} else {
				if notes[j].Timestamp.Before(notes[i].Timestamp) {
					notes[i], notes[j] = notes[j], notes[i]
				}
			}
		}
	}
}
