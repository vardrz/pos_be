package services

import (
	"pos_be/models"
	"pos_be/repositories"
)

type StockService interface {
	LogStockChange(productID uint, subProductID *uint, change int, note string) error
	GetStockLogsByProduct(productID uint) ([]models.StockLog, error)
}

type stockService struct {
	repo repositories.StockRepository
}

func NewStockService(repo repositories.StockRepository) StockService {
	return &stockService{repo}
}

func (s *stockService) LogStockChange(productID uint, subProductID *uint, change int, note string) error {
	log := models.StockLog{
		ProductID:    productID,
		SubProductID: subProductID,
		Change:       change,
		Note:         note,
	}
	return s.repo.CreateStockLog(&log)
}

func (s *stockService) GetStockLogsByProduct(productID uint) ([]models.StockLog, error) {
	return s.repo.GetStockLogsByProduct(productID)
}
