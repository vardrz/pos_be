package services

import (
	"pos_be/models"
	"pos_be/repositories"
)

type CustomerService interface {
	CreateCustomer(customer *models.Customer) error
	GetAllCustomers() ([]models.Customer, error)
	GetCustomerByID(id uint) (*models.Customer, error)
	UpdateCustomer(id uint, req models.Customer) error
	DeleteCustomer(id uint) error
	SearchCustomers(filter models.CustomerFilter) ([]models.Customer, int64, error)
}

type customerService struct {
	repo repositories.CustomerRepository
}

func NewCustomerService(repo repositories.CustomerRepository) CustomerService {
	return &customerService{repo}
}

func (s *customerService) CreateCustomer(customer *models.Customer) error {
	return s.repo.CreateCustomer(customer)
}

func (s *customerService) GetAllCustomers() ([]models.Customer, error) {
	return s.repo.GetAllCustomers()
}

func (s *customerService) GetCustomerByID(id uint) (*models.Customer, error) {
	return s.repo.FindCustomerByID(id)
}

func (s *customerService) UpdateCustomer(id uint, req models.Customer) error {
	customer, err := s.repo.FindCustomerByID(id)
	if err != nil {
		return err
	}
	customer.Name = req.Name
	customer.Phone = req.Phone
	customer.Desc = req.Desc
	return s.repo.UpdateCustomer(customer)
}

func (s *customerService) DeleteCustomer(id uint) error {
	return s.repo.DeleteCustomer(id)
}

func (s *customerService) SearchCustomers(filter models.CustomerFilter) ([]models.Customer, int64, error) {
	return s.repo.SearchCustomers(filter)
}
