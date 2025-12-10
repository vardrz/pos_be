package services

import (
	"pos_be/models"
	"pos_be/repositories"
)

type PaymentMethodService interface {
	CreatePaymentMethod(pm *models.PaymentMethod) error
	GetAllPaymentMethods() ([]models.PaymentMethod, error)
	GetPaymentMethodByID(id uint) (*models.PaymentMethod, error)
	UpdatePaymentMethod(id uint, req models.PaymentMethod) error
	DeletePaymentMethod(id uint) error
	SearchPaymentMethods(filter models.PaginationRequest) ([]models.PaymentMethod, int64, error)
}

type paymentMethodService struct {
	repo repositories.PaymentMethodRepository
}

func NewPaymentMethodService(repo repositories.PaymentMethodRepository) PaymentMethodService {
	return &paymentMethodService{repo}
}

func (s *paymentMethodService) CreatePaymentMethod(pm *models.PaymentMethod) error {
	return s.repo.CreatePaymentMethod(pm)
}

func (s *paymentMethodService) GetAllPaymentMethods() ([]models.PaymentMethod, error) {
	return s.repo.GetAllPaymentMethods()
}

func (s *paymentMethodService) GetPaymentMethodByID(id uint) (*models.PaymentMethod, error) {
	return s.repo.FindPaymentMethodByID(id)
}

func (s *paymentMethodService) UpdatePaymentMethod(id uint, req models.PaymentMethod) error {
	pm, err := s.repo.FindPaymentMethodByID(id)
	if err != nil {
		return err
	}
	pm.Name = req.Name
	pm.Desc = req.Desc
	return s.repo.UpdatePaymentMethod(pm)
}

func (s *paymentMethodService) DeletePaymentMethod(id uint) error {
	return s.repo.DeletePaymentMethod(id)
}

func (s *paymentMethodService) SearchPaymentMethods(filter models.PaginationRequest) ([]models.PaymentMethod, int64, error) {
	return s.repo.SearchPaymentMethods(filter)
}
