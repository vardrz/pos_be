package services

import (
	"pos_be/models"
	"pos_be/repositories"
)

type ProductService interface {
	CreateCategory(category *models.ProductCategory) error
	GetAllCategories() ([]models.ProductCategory, error)
	CreateProduct(product *models.Product) error
	GetAllProducts() ([]models.Product, error)
	UpdateProduct(id uint, req models.ProductUpdateRequest) error
	DeleteProduct(id uint) error
	SearchProducts(filter models.ProductFilter) ([]models.Product, int64, error)
	GetProductByID(id uint) (*models.Product, error)
}

type productService struct {
	repo      repositories.ProductRepository
	stockRepo repositories.StockRepository
}

func NewProductService(repo repositories.ProductRepository, stockRepo repositories.StockRepository) ProductService {
	return &productService{repo, stockRepo}
}

func (s *productService) CreateCategory(category *models.ProductCategory) error {
	return s.repo.CreateCategory(category)
}

func (s *productService) GetAllCategories() ([]models.ProductCategory, error) {
	return s.repo.GetAllCategories()
}

func (s *productService) CreateProduct(product *models.Product) error {
	sku, err := s.repo.GenerateSKU()
	if err != nil {
		return err
	}
	product.Sku = sku
	return s.repo.CreateProduct(product)
}

func (s *productService) GetAllProducts() ([]models.Product, error) {
	return s.repo.GetAllProducts()
}

func (s *productService) GetProductByID(id uint) (*models.Product, error) {
	return s.repo.FindProductByID(id)
}

func (s *productService) UpdateProduct(id uint, req models.ProductUpdateRequest) error {
	product, err := s.repo.FindProductByID(id)
	if err != nil {
		return err
	}

	// Update primitive fields if provided
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.CategoryID != nil {
		product.CategoryID = *req.CategoryID
	}
	if req.DefaultPrice != nil {
		product.DefaultPrice = *req.DefaultPrice
	}
	if req.HasVariant != nil {
		product.HasVariant = *req.HasVariant
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}
	if req.Stock != nil && product.Stock != *req.Stock {
		base := product.Stock
		diff := *req.Stock - product.Stock
		s.stockRepo.CreateStockLog(&models.StockLog{
			ProductID: product.ID,
			BaseStock: base,
			Change:    diff,
			Note:      "Update stok produk",
		})
		product.Stock = *req.Stock
	}

	// Handle SubProducts updates/creates
	if len(req.SubProducts) > 0 {
		for _, sp := range req.SubProducts {
			if sp.ID != nil {
				existing, err := s.repo.FindSubProductByID(*sp.ID)
				if err != nil {
					continue
				}
				if sp.Name != nil {
					existing.Name = *sp.Name
				}
				if sp.Price != nil {
					existing.Price = *sp.Price
				}
				if sp.IsActive != nil {
					existing.IsActive = *sp.IsActive
				}
				if sp.Stock != nil && existing.Stock != *sp.Stock {
					base := existing.Stock
					diff := *sp.Stock - existing.Stock
					s.stockRepo.CreateStockLog(&models.StockLog{
						ProductID:    existing.ProductID,
						SubProductID: &existing.ID,
						BaseStock:    base,
						Change:       diff,
						Note:         "Update stok produk",
					})
					existing.Stock = *sp.Stock
				}
				_ = s.repo.UpdateSubProduct(existing)
			} else {
				// create new sub product tied to this product
				newSub := models.SubProduct{ProductID: product.ID}
				if sp.Name != nil {
					newSub.Name = *sp.Name
				}
				if sp.Price != nil {
					newSub.Price = *sp.Price
				}
				if sp.Stock != nil {
					newSub.Stock = *sp.Stock
				}
				if sp.IsActive != nil {
					newSub.IsActive = *sp.IsActive
				}
				_ = s.repo.CreateSubProduct(&newSub)
			}
		}
	}

	return s.repo.UpdateProduct(product)
}

func (s *productService) DeleteProduct(id uint) error {
	return s.repo.DeleteProduct(id)
}

func (s *productService) SearchProducts(filter models.ProductFilter) ([]models.Product, int64, error) {
	return s.repo.SearchProducts(filter)
}
