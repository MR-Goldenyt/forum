package helpers

import "strings"

func NormalizeSpaces(s string) string {
	// Fields splits on any whitespace and drops empties
	parts := strings.Fields(s)
	// Join them back with a single space
	return strings.Join(parts, " ")
}
