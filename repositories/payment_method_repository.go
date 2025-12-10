package repositories

import (
	"pos_be/models"

	"gorm.io/gorm"
)

type PaymentMethodRepository interface {
	CreatePaymentMethod(pm *models.PaymentMethod) error
	GetAllPaymentMethods() ([]models.PaymentMethod, error)
	FindPaymentMethodByID(id uint) (*models.PaymentMethod, error)
	UpdatePaymentMethod(pm *models.PaymentMethod) error
	DeletePaymentMethod(id uint) error
	SearchPaymentMethods(filter models.PaginationRequest) ([]models.PaymentMethod, int64, error)
}

type paymentMethodRepository struct {
	db *gorm.DB
}

func NewPaymentMethodRepository(db *gorm.DB) PaymentMethodRepository {
	return &paymentMethodRepository{db}
}

func (r *paymentMethodRepository) CreatePaymentMethod(pm *models.PaymentMethod) error {
	return r.db.Create(pm).Error
}

func (r *paymentMethodRepository) GetAllPaymentMethods() ([]models.PaymentMethod, error) {
	var methods []models.PaymentMethod
	err := r.db.Find(&methods).Error
	return methods, err
}

func (r *paymentMethodRepository) FindPaymentMethodByID(id uint) (*models.PaymentMethod, error) {
	var pm models.PaymentMethod
	err := r.db.First(&pm, id).Error
	return &pm, err
}

func (r *paymentMethodRepository) UpdatePaymentMethod(pm *models.PaymentMethod) error {
	return r.db.Save(pm).Error
}

func (r *paymentMethodRepository) DeletePaymentMethod(id uint) error {
	return r.db.Delete(&models.PaymentMethod{}, id).Error
}

func (r *paymentMethodRepository) SearchPaymentMethods(filter models.PaginationRequest) ([]models.PaymentMethod, int64, error) {
	var methods []models.PaymentMethod
	var total int64

	query := r.db.Model(&models.PaymentMethod{})

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Order != "" {
		query = query.Order(filter.Order)
	} else {
		query = query.Order("id desc")
	}

	offset := (filter.Page - 1) * filter.Limit
	if err := query.Offset(offset).Limit(filter.Limit).Find(&methods).Error; err != nil {
		return nil, 0, err
	}

	return methods, total, nil
}
