package notes

import (
	"regexp"
)

// ExtractTags extracts all tags from note content using regex
// Tags are in the format #tagname where tagname is alphanumeric and underscores
func ExtractTags(content string) []string {
	// Regex to match #(word characters including underscores)
	tagRegex := regexp.MustCompile(`#(\w+)`)
	matches := tagRegex.FindAllStringSubmatch(content, -1)

	seen := make(map[string]bool)
	var tags []string

	for _, match := range matches {
		if len(match) > 1 {
			tag := match[1]
			// Avoid duplicate tags
			if !seen[tag] {
				tags = append(tags, tag)
				seen[tag] = true
			}
		}
	}

	return tags
}
