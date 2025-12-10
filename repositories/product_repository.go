package repositories

import (
	"fmt"
	"pos_be/models"
	"strconv"

	"gorm.io/gorm"
)

type ProductRepository interface {
	CreateCategory(category *models.ProductCategory) error
	GetAllCategories() ([]models.ProductCategory, error)
	FindCategoryByID(id uint) (*models.ProductCategory, error)
	UpdateCategory(category *models.ProductCategory) error
	DeleteCategory(id uint) error
	SearchCategories(filter models.CategoryFilter) ([]models.ProductCategory, int64, error)
	CreateProduct(product *models.Product) error
	GenerateSKU() (string, error)
	GetAllProducts() ([]models.Product, error)
	FindProductByID(id uint) (*models.Product, error)
	FindSubProductByID(id uint) (*models.SubProduct, error)
	UpdateProduct(product *models.Product) error
	UpdateSubProduct(subProduct *models.SubProduct) error
	CreateSubProduct(subProduct *models.SubProduct) error
	DeleteSubProduct(id uint) error
	SearchSubProducts(filter models.SubProductFilter) ([]models.SubProduct, int64, error)
	DeleteProduct(id uint) error
	SearchProducts(filter models.ProductFilter) ([]models.Product, int64, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) CreateCategory(category *models.ProductCategory) error {
	return r.db.Create(category).Error
}

func (r *productRepository) GetAllCategories() ([]models.ProductCategory, error) {
	var categories []models.ProductCategory
	err := r.db.Find(&categories).Error
	return categories, err
}

func (r *productRepository) FindCategoryByID(id uint) (*models.ProductCategory, error) {
	var category models.ProductCategory
	err := r.db.First(&category, id).Error
	return &category, err
}

func (r *productRepository) UpdateCategory(category *models.ProductCategory) error {
	return r.db.Save(category).Error
}

func (r *productRepository) DeleteCategory(id uint) error {
	return r.db.Delete(&models.ProductCategory{}, id).Error
}

func (r *productRepository) CreateProduct(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	err := r.db.Preload("Category").Preload("SubProducts").Find(&products).Error
	return products, err
}

func (r *productRepository) FindProductByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("SubProducts").First(&product, id).Error
	return &product, err
}

// Update helpers
func (r *productRepository) UpdateProduct(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) UpdateSubProduct(subProduct *models.SubProduct) error {
	return r.db.Save(subProduct).Error
}

func (r *productRepository) DeleteProduct(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

func (r *productRepository) FindSubProductByID(id uint) (*models.SubProduct, error) {
	var subProduct models.SubProduct
	err := r.db.First(&subProduct, id).Error
	return &subProduct, err
}

func (r *productRepository) CreateSubProduct(subProduct *models.SubProduct) error {
	return r.db.Create(subProduct).Error
}

func (r *productRepository) DeleteSubProduct(id uint) error {
	return r.db.Delete(&models.SubProduct{}, id).Error
}

func (r *productRepository) GenerateSKU() (string, error) {
	var lastProduct models.Product
	err := r.db.Order("id desc").First(&lastProduct).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "P0001", nil
		}
		return "", err
	}

	// Assuming SKU format Pxxxx
	// Extract number
	lastSku := lastProduct.Sku
	if len(lastSku) < 2 {
		return "P0001", nil // Fallback
	}

	numberPart := lastSku[1:] // Remove 'P'
	number, err := strconv.Atoi(numberPart)
	if err != nil {
		return "", err
	}

	newNumber := number + 1
	return fmt.Sprintf("P%04d", newNumber), nil
}

func (r *productRepository) SearchProducts(filter models.ProductFilter) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{}).Preload("Category").Preload("SubProducts")
	if filter.ShowStockLogs {
		query = query.
			Preload("StockLogs", func(db *gorm.DB) *gorm.DB {
				return db.Order("created_at desc").Limit(10)
			}).
			Preload("SubProducts.StockLogs", func(db *gorm.DB) *gorm.DB {
				return db.Order("created_at desc").Limit(10)
			})
	}

	// Filters
	if filter.CategoryID != nil {
		query = query.Where("category_id = ?", *filter.CategoryID)
	}
	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("name LIKE ? OR sku LIKE ?", searchTerm, searchTerm)
	}

	// Always Active (as requested)
	query = query.Where("is_active = ?", true)

	// Count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Pagination & Order
	if filter.Order != "" {
		query = query.Order(filter.Order)
	} else {
		query = query.Order("id desc")
	}

	offset := (filter.Page - 1) * filter.Limit
	if err := query.Offset(offset).Limit(filter.Limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *productRepository) SearchCategories(filter models.CategoryFilter) ([]models.ProductCategory, int64, error) {
	var categories []models.ProductCategory
	var total int64

	query := r.db.Model(&models.ProductCategory{})

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("name LIKE ?", searchTerm)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Order != "" {
		query = query.Order(filter.Order)
	} else {
		query = query.Order("id desc")
	}

	offset := (filter.Page - 1) * filter.Limit
	if err := query.Offset(offset).Limit(filter.Limit).Find(&categories).Error; err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}

func (r *productRepository) SearchSubProducts(filter models.SubProductFilter) ([]models.SubProduct, int64, error) {
	var subs []models.SubProduct
	var total int64

	query := r.db.Model(&models.SubProduct{})

	if filter.ProductID != nil {
		query = query.Where("product_id = ?", *filter.ProductID)
	}
	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("name LIKE ?", searchTerm)
	}

	query = query.Where("is_active = ?", true)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Order != "" {
		query = query.Order(filter.Order)
	} else {
		query = query.Order("id desc")
	}

	offset := (filter.Page - 1) * filter.Limit
	if err := query.Offset(offset).Limit(filter.Limit).Find(&subs).Error; err != nil {
		return nil, 0, err
	}

	return subs, total, nil
}
