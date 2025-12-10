package models

import "gorm.io/gorm"

type ProductCategory struct {
	gorm.Model
	Name string `json:"name"`
	Desc string `json:"desc"`
}

type Product struct {
	gorm.Model
	CategoryID   uint            `json:"category_id"`
	Category     ProductCategory `json:"category" gorm:"foreignKey:CategoryID"`
	Name         string          `json:"name"`
	Sku          string          `json:"sku" gorm:"unique"`
	DefaultPrice float64         `json:"default_price"`
	Stock        int             `json:"stock"`
	HasVariant   bool            `json:"has_variant"`
	IsActive     bool            `json:"is_active" gorm:"default:true"`
	SubProducts  []SubProduct    `json:"sub_products" gorm:"foreignKey:ProductID"`
	StockLogs    []StockLog      `json:"stock_logs" gorm:"foreignKey:ProductID"`
}

type SubProduct struct {
	gorm.Model
	ProductID uint       `json:"product_id"`
	Name      string     `json:"name"` // e.g. S, M, L, XL
	Price     float64    `json:"price"`
	Stock     int        `json:"stock"`
	IsActive  bool       `json:"is_active" gorm:"default:true"`
	StockLogs []StockLog `json:"stock_logs" gorm:"foreignKey:SubProductID"`
}
