package utils

import "strings"

func Deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return strings.TrimSpace(s[:maxLen]) + "..."
}
