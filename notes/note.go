package notes

import "time"

// Note represents a single note entry
type Note struct {
	Content   string
	Tags      []string
	Timestamp time.Time
	FilePath  string // Path to the file containing this note
	LineNum   int    // Line number where the note starts (time heading)
}

// Mode represents the application mode
type Mode int

const (
	CaptureMode Mode = iota
	QueryMode
)
