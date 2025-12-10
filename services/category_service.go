package services

import (
    "pos_be/models"
    "pos_be/repositories"
)

type CategoryService interface {
    CreateCategory(category *models.ProductCategory) error
    GetAllCategories() ([]models.ProductCategory, error)
    GetCategoryByID(id uint) (*models.ProductCategory, error)
    UpdateCategory(id uint, req models.ProductCategory) error
    DeleteCategory(id uint) error
    SearchCategories(filter models.CategoryFilter) ([]models.ProductCategory, int64, error)
}

type categoryService struct {
    repo repositories.ProductRepository
}

func NewCategoryService(repo repositories.ProductRepository) CategoryService {
    return &categoryService{repo}
}

func (s *categoryService) CreateCategory(category *models.ProductCategory) error {
    return s.repo.CreateCategory(category)
}

func (s *categoryService) GetAllCategories() ([]models.ProductCategory, error) {
    return s.repo.GetAllCategories()
}

func (s *categoryService) GetCategoryByID(id uint) (*models.ProductCategory, error) {
    return s.repo.FindCategoryByID(id)
}

func (s *categoryService) UpdateCategory(id uint, req models.ProductCategory) error {
    category, err := s.repo.FindCategoryByID(id)
    if err != nil {
        return err
    }
    category.Name = req.Name
    category.Desc = req.Desc
    return s.repo.UpdateCategory(category)
}

func (s *categoryService) DeleteCategory(id uint) error {
    return s.repo.DeleteCategory(id)
}

func (s *categoryService) SearchCategories(filter models.CategoryFilter) ([]models.ProductCategory, int64, error) {
    return s.repo.SearchCategories(filter)
}
