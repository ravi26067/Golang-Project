type Book struct {
	ID        string  `json:"id"`
	Title     string  `json:title`
	Author    string  `json:author`
	Price     float64 `json:price`
	Stock     int     `json:stock`
	CreatedAt string  `json:created_at`
	UpdatedAt string  `json:updated_at`
}

type CreateBookRequest struct {
	Title  string  `json:title`
	Author string  `json:author`
	Price  float64 `json:price`
	Stock  int     `json:stock`
}