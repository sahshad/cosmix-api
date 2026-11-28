package utils

func Map[S, T any](items []S, mapper func(S) T) []T {
	result := make([]T, 0, len(items))

	for _, item := range items {
		result = append(result, mapper(item))
	}

	return result
}
