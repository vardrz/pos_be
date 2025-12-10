package models

type PaginationRequest struct {
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Order string `json:"order"` // e.g. "id desc"
}

type ProductFilter struct {
	PaginationRequest
	CategoryID    *uint  `json:"category_id"`
	Search        string `json:"search"`
	ShowStockLogs bool   `json:"show_stock_logs"`
}

type TransactionFilter struct {
	PaginationRequest
	TransactionNo string `json:"transaction_no"`
	StartDate     string `json:"start_date"` // YYYY-MM-DD
	EndDate       string `json:"end_date"`   // YYYY-MM-DD
	Status        string `json:"status"`
}

type CustomerFilter struct {
	PaginationRequest
	Search string `json:"search"`
}

type CategoryFilter struct {
	PaginationRequest
	Search string `json:"search"`
}

type SubProductFilter struct {
	PaginationRequest
	ProductID *uint  `json:"product_id"`
	Search    string `json:"search"`
}

type SubProductUpdate struct {
	ID       *uint    `json:"ID"`
	Name     *string  `json:"name"`
	Price    *float64 `json:"price"`
	Stock    *int     `json:"stock"`
	IsActive *bool    `json:"is_active"`
}

type ProductUpdateRequest struct {
	Name         *string            `json:"name"`
	CategoryID   *uint              `json:"category_id"`
	DefaultPrice *float64           `json:"default_price"`
	Stock        *int               `json:"stock"`
	HasVariant   *bool              `json:"has_variant"`
	IsActive     *bool              `json:"is_active"`
	SubProducts  []SubProductUpdate `json:"sub_products"`
}
