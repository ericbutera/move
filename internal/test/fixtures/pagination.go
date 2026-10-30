package fixtures

type PageCursor struct {
	ID int `json:"id"`
}

func (cursor PageCursor) Valid() bool { return cursor.ID > 0 }

func PaginationRows() []int { return []int{5, 4, 3, 2, 1} }
