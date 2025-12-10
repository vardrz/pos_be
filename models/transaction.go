package models

import (
	"time"

	"gorm.io/gorm"
)

type TransactionStatus string

const (
	TransactionStatusPaid     TransactionStatus = "paid"
	TransactionStatusHalfPaid TransactionStatus = "half_paid"
	TransactionStatusCanceled TransactionStatus = "canceled"
)

type TransactionHeader struct {
	gorm.Model
	TransactionNo string              `json:"transaction_no" gorm:"unique;size:100"`
	DateTime      time.Time           `json:"datetime"`
	CustomerID    *uint               `json:"customer_id"`
	Customer      *Customer           `json:"customer" gorm:"foreignKey:CustomerID"`
	UserID        uint                `json:"user_id"` // Admin/User who processed the transaction
	Admin         Admin               `json:"admin" gorm:"foreignKey:UserID"`
	Discount      float64             `json:"discount"`
	AddPrice      float64             `json:"add_price"`
	SubTotal      float64             `json:"subtotal"` // Original price before disc/add
	Total         float64             `json:"total"`    // Final price
	Status        TransactionStatus   `json:"status" gorm:"type:enum('paid','half_paid','canceled');default:'paid'"`
	Details       []TransactionDetail `json:"details" gorm:"foreignKey:TransactionHeaderID"`
	Payments      []Payment           `json:"payments" gorm:"foreignKey:TransactionHeaderID"`
}

type TransactionDetail struct {
	gorm.Model
	TransactionHeaderID uint        `json:"transaction_header_id"`
	ProductID           uint        `json:"product_id"`
	Product             Product     `json:"product" gorm:"foreignKey:ProductID"`
	SubProductID        *uint       `json:"sub_product_id"`
	SubProduct          *SubProduct `json:"sub_product" gorm:"foreignKey:SubProductID"`
	Qty                 int         `json:"qty"`
	Price               float64     `json:"price"` // Unit price
	Total               float64     `json:"total"` // Qty * Price
}
