package repositories

import (
	"fmt"
	"math/rand"
	"pos_be/models"
	"time"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	CreateTransaction(header *models.TransactionHeader) error
	GenerateTransactionNo() string
	FindByID(id uint) (*models.TransactionHeader, error)
	FindAllByDateRange(startDate, endDate time.Time) ([]models.TransactionHeader, error)
	// UpdateStatus, Search
	UpdateStatus(id uint, status models.TransactionStatus) error
	SearchTransactions(filter models.TransactionFilter) ([]models.TransactionHeader, int64, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db}
}

func (r *transactionRepository) UpdateStatus(id uint, status models.TransactionStatus) error {
	return r.db.Model(&models.TransactionHeader{}).Where("id = ?", id).Update("status", status).Error
}

func (r *transactionRepository) SearchTransactions(filter models.TransactionFilter) ([]models.TransactionHeader, int64, error) {
	var headers []models.TransactionHeader
	var total int64

	query := r.db.Model(&models.TransactionHeader{}).
		Preload("Details").
		Preload("Details.Product").
		Preload("Details.SubProduct").
		Preload("Payments").
		Preload("Payments.PaymentMethod").
		Preload("Customer").
		Preload("Admin")

	// Filters
	if filter.TransactionNo != "" {
		query = query.Where("transaction_no LIKE ?", "%"+filter.TransactionNo+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.StartDate != "" && filter.EndDate != "" {
		query = query.Where("date_time BETWEEN ? AND ?", filter.StartDate+" 00:00:00", filter.EndDate+" 23:59:59")
	}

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
	if err := query.Offset(offset).Limit(filter.Limit).Find(&headers).Error; err != nil {
		return nil, 0, err
	}

	return headers, total, nil
}

func (r *transactionRepository) FindAllByDateRange(startDate, endDate time.Time) ([]models.TransactionHeader, error) {
	var headers []models.TransactionHeader
	err := r.db.Preload("Details").Preload("Details.Product").Preload("Details.SubProduct").Preload("Payments").Preload("Payments.PaymentMethod").Where("date_time BETWEEN ? AND ?", startDate, endDate).Find(&headers).Error
	return headers, err
}

func (r *transactionRepository) GenerateTransactionNo() string {
	now := time.Now()
	datePart := now.Format("20060102150405")
	randomPart := rand.Intn(999)
	return fmt.Sprintf("TRX%s%03d", datePart, randomPart)
}

func (r *transactionRepository) CreateTransaction(header *models.TransactionHeader) error {
	return r.db.Create(header).Error
}

func (r *transactionRepository) FindByID(id uint) (*models.TransactionHeader, error) {
	var header models.TransactionHeader
	err := r.db.Preload("Details").Preload("Details.Product").Preload("Details.SubProduct").Preload("Payments").Preload("Payments.PaymentMethod").Preload("Customer").Preload("Admin").First(&header, id).Error
	return &header, err
}
