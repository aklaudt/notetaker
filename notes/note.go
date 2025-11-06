package notes

import "time"

// Note represents a single note entry
type Note struct {
	Content   string
	Tags      []string
	Timestamp time.Time
}

// Mode represents the application mode
type Mode int

const (
	CaptureMode Mode = iota
	QueryMode
)
