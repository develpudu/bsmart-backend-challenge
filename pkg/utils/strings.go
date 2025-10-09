package utils

import (
	"strings"
)

// NormalizeSearchQuery normalizes a search query for database operations
func NormalizeSearchQuery(query string) string {
	// Trim whitespace and convert to lowercase
	normalized := strings.TrimSpace(strings.ToLower(query))
	
	// Replace multiple spaces with single space
	normalized = strings.Join(strings.Fields(normalized), " ")
	
	return normalized
}

// ContainsIgnoreCase checks if a string contains a substring (case-insensitive)
func ContainsIgnoreCase(str, substr string) bool {
	return strings.Contains(strings.ToLower(str), strings.ToLower(substr))
}

// IsEmpty checks if a string is empty or contains only whitespace
func IsEmpty(str string) bool {
	return strings.TrimSpace(str) == ""
}

// Truncate truncates a string to a maximum length
func Truncate(str string, maxLength int) string {
	if len(str) <= maxLength {
		return str
	}
	return str[:maxLength] + "..."
}