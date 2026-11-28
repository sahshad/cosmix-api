package utils

func Deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
