package utils

import "github.com/google/uuid"

func String(id uuid.UUID) string {
	return id.String()
}

func StringPtr(id *uuid.UUID) string {
	if id == nil {
		return ""
	}

	return id.String()
}

func ParseOptional(value string) (uuid.UUID, error) {
	if value == "" {
		return uuid.Nil, nil
	}

	return uuid.Parse(value)
}

func ParseOptionalPtr(value string) (*uuid.UUID, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func ParseMany(values []string) ([]uuid.UUID, error) {
	result := make([]uuid.UUID, 0, len(values))

	for _, value := range values {
		parsed, err := uuid.Parse(value)
		if err != nil {
			return nil, err
		}

		result = append(result, parsed)
	}

	return result, nil
}
