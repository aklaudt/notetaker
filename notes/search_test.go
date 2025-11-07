package notes

import (
	"testing"
)

func TestFilterByMultipleTags(t *testing.T) {
	// Create test notes with various tag combinations
	notes := []Note{
		{Content: "Note 1", Tags: []string{"bug", "urgent"}},
		{Content: "Note 2", Tags: []string{"bug", "performance"}},
		{Content: "Note 3", Tags: []string{"bug", "urgent", "ui"}},
		{Content: "Note 4", Tags: []string{"feature", "ui"}},
		{Content: "Note 5", Tags: []string{"bug"}},
	}

	tests := []struct {
		name     string
		tags     []string
		expected int // expected number of results
	}{
		{
			name:     "Single tag",
			tags:     []string{"bug"},
			expected: 4, // Notes 1, 2, 3, 5
		},
		{
			name:     "Two tags - bug and urgent",
			tags:     []string{"bug", "urgent"},
			expected: 2, // Notes 1, 3
		},
		{
			name:     "Two tags - bug and performance",
			tags:     []string{"bug", "performance"},
			expected: 1, // Note 2
		},
		{
			name:     "Three tags",
			tags:     []string{"bug", "urgent", "ui"},
			expected: 1, // Note 3
		},
		{
			name:     "No matching notes",
			tags:     []string{"bug", "performance", "ui"},
			expected: 0, // No notes have all three
		},
		{
			name:     "Empty tags",
			tags:     []string{},
			expected: 5, // All notes
		},
		{
			name:     "Case insensitive",
			tags:     []string{"BUG", "URGENT"},
			expected: 2, // Notes 1, 3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilterByMultipleTags(notes, tt.tags)
			if len(result) != tt.expected {
				t.Errorf("FilterByMultipleTags(%v) returned %d notes, expected %d",
					tt.tags, len(result), tt.expected)
			}
		})
	}
}

func TestFilterByTag(t *testing.T) {
	notes := []Note{
		{Content: "Note 1", Tags: []string{"bug"}},
		{Content: "Note 2", Tags: []string{"feature"}},
		{Content: "Note 3", Tags: []string{"bug", "urgent"}},
	}

	tests := []struct {
		name     string
		tag      string
		expected int
	}{
		{
			name:     "Find bug tag",
			tag:      "bug",
			expected: 2,
		},
		{
			name:     "Find feature tag",
			tag:      "feature",
			expected: 1,
		},
		{
			name:     "Empty tag",
			tag:      "",
			expected: 3,
		},
		{
			name:     "Case insensitive",
			tag:      "BUG",
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilterByTag(notes, tt.tag)
			if len(result) != tt.expected {
				t.Errorf("FilterByTag(%q) returned %d notes, expected %d",
					tt.tag, len(result), tt.expected)
			}
		})
	}
}

func TestFilterByContent(t *testing.T) {
	notes := []Note{
		{Content: "Fix login bug in authentication"},
		{Content: "Add new feature for user profiles"},
		{Content: "Update documentation"},
	}

	tests := []struct {
		name     string
		query    string
		expected int
	}{
		{
			name:     "Find login",
			query:    "login",
			expected: 1,
		},
		{
			name:     "Find feature",
			query:    "feature",
			expected: 1,
		},
		{
			name:     "Empty query",
			query:    "",
			expected: 3,
		},
		{
			name:     "Case insensitive",
			query:    "FIX",
			expected: 1,
		},
		{
			name:     "Partial match",
			query:    "docu",
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilterByContent(notes, tt.query)
			if len(result) != tt.expected {
				t.Errorf("FilterByContent(%q) returned %d notes, expected %d",
					tt.query, len(result), tt.expected)
			}
		})
	}
}
