package repositories

import (
	"pos_be/models"

	"gorm.io/gorm"
)

type StockRepository interface {
	CreateStockLog(log *models.StockLog) error
	GetStockLogsByProduct(productID uint) ([]models.StockLog, error)
}

type stockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepository{db}
}

func (r *stockRepository) CreateStockLog(log *models.StockLog) error {
	return r.db.Create(log).Error
}

func (r *stockRepository) GetStockLogsByProduct(productID uint) ([]models.StockLog, error) {
	var logs []models.StockLog
	err := r.db.Where("product_id = ?", productID).Find(&logs).Error
	return logs, err
}
