package models

import "gorm.io/gorm"

type PaymentMethod struct {
	gorm.Model
	Name string `json:"name"`
	Desc string `json:"desc"`
}

type Payment struct {
	gorm.Model
	TransactionHeaderID uint          `json:"transaction_header_id"`
	PaymentMethodID     uint          `json:"payment_method_id"`
	PaymentMethod       PaymentMethod `json:"payment_method" gorm:"foreignKey:PaymentMethodID"`
	Nominal             float64       `json:"nominal"`
}
