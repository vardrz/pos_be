package services

import (
    "pos_be/models"
    "pos_be/repositories"
)

type SubProductService interface {
    CreateSubProduct(sub *models.SubProduct) error
    GetSubProductByID(id uint) (*models.SubProduct, error)
    UpdateSubProduct(id uint, req models.SubProduct) error
    DeleteSubProduct(id uint) error
    SearchSubProducts(filter models.SubProductFilter) ([]models.SubProduct, int64, error)
}

type subProductService struct {
    repo      repositories.ProductRepository
    stockRepo repositories.StockRepository
}

func NewSubProductService(repo repositories.ProductRepository, stockRepo repositories.StockRepository) SubProductService {
    return &subProductService{repo, stockRepo}
}

func (s *subProductService) CreateSubProduct(sub *models.SubProduct) error {
    return s.repo.CreateSubProduct(sub)
}

func (s *subProductService) GetSubProductByID(id uint) (*models.SubProduct, error) {
    return s.repo.FindSubProductByID(id)
}

func (s *subProductService) UpdateSubProduct(id uint, req models.SubProduct) error {
    sub, err := s.repo.FindSubProductByID(id)
    if err != nil {
        return err
    }

    if sub.Stock != req.Stock {
        base := sub.Stock
        diff := req.Stock - sub.Stock
        s.stockRepo.CreateStockLog(&models.StockLog{
            ProductID:    sub.ProductID,
            SubProductID: &sub.ID,
            BaseStock:    base,
            Change:       diff,
            Note:         "Update stok produk",
        })
        sub.Stock = req.Stock
    }

    sub.Name = req.Name
    sub.Price = req.Price
    sub.IsActive = req.IsActive

    return s.repo.UpdateSubProduct(sub)
}

func (s *subProductService) DeleteSubProduct(id uint) error {
    return s.repo.DeleteSubProduct(id)
}

func (s *subProductService) SearchSubProducts(filter models.SubProductFilter) ([]models.SubProduct, int64, error) {
    return s.repo.SearchSubProducts(filter)
}
