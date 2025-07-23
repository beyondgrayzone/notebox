package tags

import "notebox/wiki/internal/core/excerpt"

// ExtractExcerptFromContent parses markdown (including frontmatter) and returns a short plain-text excerpt.
func ExtractExcerptFromContent(raw string) string {
	return excerpt.FromContent(raw)
}
