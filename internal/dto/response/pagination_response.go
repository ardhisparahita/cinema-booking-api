package response

type PaginationResponse struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// PaginatedResponse adalah bentuk standar response list berpagination. Dipakai semua
// endpoint list supaya kunci JSON-nya selalu "data" dan "pagination".
type PaginatedResponse[T any] struct {
	Data       []T                `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

// NewPaginatedResponse membuat PaginatedResponse. Slice nil diubah menjadi slice kosong
// supaya JSON-nya "[]" dan bukan "null".
func NewPaginatedResponse[T any](items []T, pagination PaginationResponse) PaginatedResponse[T] {
	if items == nil {
		items = []T{}
	}

	return PaginatedResponse[T]{
		Data:       items,
		Pagination: pagination,
	}
}
