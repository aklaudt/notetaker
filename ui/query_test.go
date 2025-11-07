package ui

import (
	"reflect"
	"testing"
)

func TestExtractTags(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected []string
	}{
		{
			name:     "Single tag",
			query:    "#bug",
			expected: []string{"bug"},
		},
		{
			name:     "Multiple tags",
			query:    "#bug #performance #ui",
			expected: []string{"bug", "performance", "ui"},
		},
		{
			name:     "Tags with content",
			query:    "#bug login error",
			expected: []string{"bug"},
		},
		{
			name:     "Multiple tags with content",
			query:    "#bug #performance login error",
			expected: []string{"bug", "performance"},
		},
		{
			name:     "No tags",
			query:    "just some text",
			expected: nil,
		},
		{
			name:     "Empty query",
			query:    "",
			expected: nil,
		},
		{
			name:     "Tag with trailing space",
			query:    "#bug ",
			expected: []string{"bug"},
		},
		{
			name:     "Incomplete tag (just #)",
			query:    "#",
			expected: nil,
		},
		{
			name:     "Multiple tags with incomplete tag at end",
			query:    "#bug #performance #",
			expected: []string{"bug", "performance"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractTags(tt.query)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("extractTags(%q) = %v, expected %v",
					tt.query, result, tt.expected)
			}
		})
	}
}

func TestExtractNonTagContent(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected string
	}{
		{
			name:     "Only tags",
			query:    "#bug #performance",
			expected: "",
		},
		{
			name:     "Tags with content",
			query:    "#bug login error",
			expected: "login error",
		},
		{
			name:     "Content before tags",
			query:    "login error #bug",
			expected: "login error",
		},
		{
			name:     "Mixed tags and content",
			query:    "#bug login #performance error",
			expected: "login error",
		},
		{
			name:     "Only content",
			query:    "just some text",
			expected: "just some text",
		},
		{
			name:     "Empty query",
			query:    "",
			expected: "",
		},
		{
			name:     "Single word content",
			query:    "#bug login",
			expected: "login",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractNonTagContent(tt.query)
			if result != tt.expected {
				t.Errorf("extractNonTagContent(%q) = %q, expected %q",
					tt.query, result, tt.expected)
			}
		})
	}
}
