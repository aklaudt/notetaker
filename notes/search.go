package notes

import (
	"strings"
)

// FilterByContent filters notes by exact substring match in content
// Uses case-insensitive matching like a code editor search
func FilterByContent(notes []Note, query string) []Note {
	if query == "" {
		return notes
	}

	query = strings.ToLower(query)
	var filtered []Note

	for _, note := range notes {
		if strings.Contains(strings.ToLower(note.Content), query) {
			filtered = append(filtered, note)
		}
	}

	return filtered
}

// GetAllTags returns a sorted list of all unique tags from notes
func GetAllTags(notes []Note) []string {
	tagMap := make(map[string]bool)

	for _, note := range notes {
		for _, tag := range note.Tags {
			tagMap[tag] = true
		}
	}

	var tags []string
	for tag := range tagMap {
		tags = append(tags, tag)
	}

	return tags
}

// FilterByTag filters notes to those containing a specific tag
func FilterByTag(notes []Note, tag string) []Note {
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

// TruncateText truncates text to maxLength with ellipsis
func TruncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}
	if maxLength < 3 {
		return "..."
	}
	return text[:maxLength-3] + "..."
}
