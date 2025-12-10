package services

import (
	"pos_be/models"
	"pos_be/repositories"
	"time"
)

type ReportService interface {
	GetMonthlyReport(month, year int) (map[string]interface{}, error)
}

type reportService struct {
	transactionRepo repositories.TransactionRepository
}

func NewReportService(transactionRepo repositories.TransactionRepository) ReportService {
	return &reportService{transactionRepo}
}

func (s *reportService) GetMonthlyReport(month, year int) (map[string]interface{}, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	transactions, err := s.transactionRepo.FindAllByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	var totalRevenue float64
	var totalTransactions int
	var soldProducts = make(map[string]int)

	for _, tx := range transactions {
		if tx.Status == models.TransactionStatusCanceled {
			continue
		}
		totalRevenue += tx.Total
		totalTransactions++

		for _, det := range tx.Details {
			productName := det.Product.Name
			if det.SubProduct != nil {
				productName += " - " + det.SubProduct.Name
			}
			soldProducts[productName] += det.Qty
		}
	}

	return map[string]interface{}{
		"month":              month,
		"year":               year,
		"total_revenue":      totalRevenue,
		"total_transactions": totalTransactions,
		"sold_products":      soldProducts,
		"transactions":       transactions, // Include raw data for csv export if needed
	}, nil
}
