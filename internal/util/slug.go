// Package util provides small, dependency-free helpers shared across packages.
package util

import (
	"regexp"
	"strings"
)

var slugInvalid = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify normalizes a string into a URL-safe slug.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugInvalid.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// CountWords counts whitespace-separated words in plain text.
// Use after stripping HTML.
func CountWords(s string) int {
	if strings.TrimSpace(s) == "" {
		return 0
	}
	return len(strings.Fields(s))
}

// StripHTML removes tags very loosely — adequate for word counting,
// not a security boundary. Use a sanitizer before persisting user HTML.
func StripHTML(s string) string {
	return tagRegex.ReplaceAllString(s, " ")
}

var tagRegex = regexp.MustCompile(`<[^>]*>`)
