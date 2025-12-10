package models

import "gorm.io/gorm"

type StockLog struct {
	gorm.Model
	ProductID    uint        `json:"product_id"`
	Product      Product     `json:"product" gorm:"foreignKey:ProductID"`
	SubProductID *uint       `json:"sub_product_id"`
	SubProduct   *SubProduct `json:"sub_product" gorm:"foreignKey:SubProductID"`
	BaseStock    int         `json:"base_stock"`
	Change       int         `json:"change"` // -5 or +5
	Note         string      `json:"note"`
}
