package utils

import "strings"

// StringHelper provides string utility functions
type StringHelper struct{}

// NewStringHelper creates a new StringHelper instance
func NewStringHelper() *StringHelper {
	return &StringHelper{}
}

// ToLowerTrimmed converts a string to lowercase and trims whitespace
func (h *StringHelper) ToLowerTrimmed(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// IsEmpty checks if a string is empty after trimming
func (h *StringHelper) IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// ParseBool parses a string to boolean with default fallback
func (h *StringHelper) ParseBool(s string, defaultValue bool) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return defaultValue
	}
}

// InSlice checks if a string exists in a slice
func (h *StringHelper) InSlice(needle string, haystack []string) bool {
	for _, item := range haystack {
		if item == needle {
			return true
		}
	}
	return false
}
