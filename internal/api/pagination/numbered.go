package pagination

import "errors"

const (
	DefaultPageSize = 20

	MaxPageSize = 100

	MaxPage = 100000
)

var ErrInvalidPage = errors.New("page must be between 1 and 100000 and per_page between 1 and 100")

func PageCount(total, perPage int) int {
	if total <= 0 {
		return 0
	}

	return 1 + (total-1)/perPage
}
