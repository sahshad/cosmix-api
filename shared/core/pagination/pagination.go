package pagination

type Request struct {
	Page  int64
	Limit int64
}

type Response struct {
	TotalCount int64
	Page       int64
	Limit      int64
	TotalPages int64
}

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func TotalPages[T Integer](total, limit T) T {
	if total <= 0 || limit <= 0 {
		return 0
	}

	return (total + limit - 1) / limit
}

func Offset[T Integer](page, limit T) T {
	if page < 1 {
		return 0
	}

	return (page - 1) * limit
}

func Normalize[T Integer](page, limit, defaultLimit, maxLimit T) (T, T) {
	if page < 1 {
		page = 1
	}

	if limit <= 0 {
		limit = defaultLimit
	}

	if limit > maxLimit {
		limit = maxLimit
	}

	return page, limit
}
