package notes

import (
	"reflect"
	"testing"
)

// TestExtractTags tests the tag extraction functionality
func TestExtractTags(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantTags []string
	}{
		{
			name:     "single tag",
			content:  "This is a note with #test tag",
			wantTags: []string{"test"},
		},
		{
			name:     "multiple tags",
			content:  "Note with #golang and #testing tags",
			wantTags: []string{"golang", "testing"},
		},
		{
			name:     "duplicate tags",
			content:  "Note with #test tag and another #test tag",
			wantTags: []string{"test"},
		},
		{
			name:     "tags with underscores",
			content:  "Tags: #my_tag #another_tag_here",
			wantTags: []string{"my_tag", "another_tag_here"},
		},
		{
			name:     "tags with numbers",
			content:  "Tags: #tag1 #tag2 #tag123",
			wantTags: []string{"tag1", "tag2", "tag123"},
		},
		{
			name:     "no tags",
			content:  "This note has no tags at all",
			wantTags: []string{},
		},
		{
			name:     "empty content",
			content:  "",
			wantTags: []string{},
		},
		{
			name:     "tag at start of line",
			content:  "#important This is important",
			wantTags: []string{"important"},
		},
		{
			name:     "tag at end of line",
			content:  "End of note #done",
			wantTags: []string{"done"},
		},
		{
			name:     "multiple tags on multiple lines",
			content:  "First line #tag1\nSecond line #tag2\nThird line #tag3",
			wantTags: []string{"tag1", "tag2", "tag3"},
		},
		{
			name:     "hash without tag",
			content:  "This # is not a tag",
			wantTags: []string{},
		},
		{
			name:     "mixed case tags",
			content:  "#Test #GOLANG #MixedCase",
			wantTags: []string{"Test", "GOLANG", "MixedCase"},
		},
		{
			name:     "tags in middle of words should not match",
			content:  "email@example.com and other#stuff",
			wantTags: []string{"stuff"}, // only "stuff" should match as a tag
		},
		{
			name:     "special characters after hash",
			content:  "#tag1 #tag-2 #tag.3",
			wantTags: []string{"tag1", "tag"}, // tag1 matches fully, tag-2 and tag.3 both extract "tag" (but deduped)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTags := ExtractTags(tt.content)

			// Handle nil vs empty slice comparison
			if len(gotTags) == 0 && len(tt.wantTags) == 0 {
				return
			}

			if !reflect.DeepEqual(gotTags, tt.wantTags) {
				t.Errorf("ExtractTags() = %v, want %v", gotTags, tt.wantTags)
			}
		})
	}
}

// TestExtractTagsPreservesOrder tests that the order of tags is preserved
func TestExtractTagsPreservesOrder(t *testing.T) {
	content := "First #alpha then #beta then #gamma"
	tags := ExtractTags(content)

	if len(tags) != 3 {
		t.Fatalf("Expected 3 tags, got %d", len(tags))
	}

	expectedOrder := []string{"alpha", "beta", "gamma"}
	for i, tag := range tags {
		if tag != expectedOrder[i] {
			t.Errorf("Tag at position %d: got %s, want %s", i, tag, expectedOrder[i])
		}
	}
}

// TestExtractTagsDeduplication tests that duplicate tags are handled correctly
func TestExtractTagsDeduplication(t *testing.T) {
	content := "#test #golang #test #python #golang #test"
	tags := ExtractTags(content)

	// Should only have unique tags
	seen := make(map[string]bool)
	for _, tag := range tags {
		if seen[tag] {
			t.Errorf("Tag %s appears more than once in result", tag)
		}
		seen[tag] = true
	}

	// Should have exactly 3 unique tags
	if len(tags) != 3 {
		t.Errorf("Expected 3 unique tags, got %d: %v", len(tags), tags)
	}
}

// BenchmarkExtractTags benchmarks the tag extraction
func BenchmarkExtractTags(b *testing.B) {
	content := `This is a longer note with multiple tags #golang #testing #performance
	It has several lines and multiple tags throughout the content.
	Tags like #benchmark and #optimization are important for #performance testing.
	Let's add some more tags: #test #code #development #engineering`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ExtractTags(content)
	}
}
