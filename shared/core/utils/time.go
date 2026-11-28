package utils

import "time"

func Format(t time.Time) string {
	return t.Format(time.RFC3339)
}

func FormatPtr(t *time.Time) string {
	if t == nil {
		return ""
	}

	return t.Format(time.RFC3339)
}

func FormatPtrOptional(t *time.Time) *string {
	if t == nil {
		return nil
	}

	formatted := t.Format(time.RFC3339)

	return &formatted
}
