package routes

import (
	"pos_be/config"
	"pos_be/controllers"
	"pos_be/middleware"
	"pos_be/repositories"
	"pos_be/services"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	db := config.DB

	// Repositories
	userRepo := repositories.NewUserRepository(db)
	productRepo := repositories.NewProductRepository(db)
	customerRepo := repositories.NewCustomerRepository(db)
	stockRepo := repositories.NewStockRepository(db)
	paymentMethodRepo := repositories.NewPaymentMethodRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)

	// Services
	authService := services.NewAuthService(userRepo)
	productService := services.NewProductService(productRepo, stockRepo)
	categoryService := services.NewCategoryService(productRepo)
	subProductService := services.NewSubProductService(productRepo, stockRepo)
	customerService := services.NewCustomerService(customerRepo)
	paymentMethodService := services.NewPaymentMethodService(paymentMethodRepo)
	transactionService := services.NewTransactionService(transactionRepo, productRepo, stockRepo)
	reportService := services.NewReportService(transactionRepo)

	// Controllers
	authController := controllers.NewAuthController(authService)
	productController := controllers.NewProductController(productService)
	categoryController := controllers.NewCategoryController(categoryService)
	subProductController := controllers.NewSubProductController(subProductService)
	customerController := controllers.NewCustomerController(customerService)
	paymentMethodController := controllers.NewPaymentMethodController(paymentMethodService)
	transactionController := controllers.NewTransactionController(transactionService)
	reportController := controllers.NewReportController(reportService)

	// Routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
	}

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		// Categories
		api.POST("/categories", categoryController.CreateCategory)
		api.GET("/categories", categoryController.GetAllCategories)
		api.POST("/categories/search", categoryController.SearchCategories)
		api.PUT("/categories/:id", categoryController.UpdateCategory)
		api.DELETE("/categories/:id", categoryController.DeleteCategory)

		// Products
		api.POST("/products", productController.CreateProduct)
		api.GET("/products", productController.GetAllProducts)
		api.POST("/products/search", productController.SearchProducts)
		api.PUT("/products/:id", productController.UpdateProduct)
		api.DELETE("/products/:id", productController.DeleteProduct)

		// Sub Products
		api.POST("/sub-products", subProductController.CreateSubProduct)
		api.POST("/sub-products/search", subProductController.SearchSubProducts)
		api.PUT("/sub-products/:id", subProductController.UpdateSubProduct)
		api.DELETE("/sub-products/:id", subProductController.DeleteSubProduct)

		// Customers
		api.POST("/customers", customerController.CreateCustomer)
		api.GET("/customers", customerController.GetAllCustomers)
		api.POST("/customers/search", customerController.SearchCustomers)
		api.PUT("/customers/:id", customerController.UpdateCustomer)
		api.DELETE("/customers/:id", customerController.DeleteCustomer)

		// Payment Methods
		api.POST("/payment-methods", paymentMethodController.CreatePaymentMethod)
		api.GET("/payment-methods", paymentMethodController.GetAllPaymentMethods)
		api.POST("/payment-methods/search", paymentMethodController.SearchPaymentMethods)
		api.PUT("/payment-methods/:id", paymentMethodController.UpdatePaymentMethod)
		api.DELETE("/payment-methods/:id", paymentMethodController.DeletePaymentMethod)

		// Transactions
		api.POST("/transactions", transactionController.CreateTransaction)
		api.GET("/transactions/:id", transactionController.GetTransactionByID)
		api.PUT("/transactions/:id/status", transactionController.UpdateStatus)
		api.POST("/transactions/search", transactionController.SearchTransactions)

		// Reports
		api.GET("/reports/monthly", reportController.GetMonthlyReport)
	}
}
