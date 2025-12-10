package controllers

import (
	"net/http"
	"pos_be/models"
	"pos_be/services"
	"pos_be/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CustomerController struct {
	service services.CustomerService
}

func NewCustomerController(service services.CustomerService) *CustomerController {
	return &CustomerController{service}
}

func (c *CustomerController) CreateCustomer(ctx *gin.Context) {
	var customer models.Customer
	if err := ctx.ShouldBindJSON(&customer); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	if err := c.service.CreateCustomer(&customer); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, response.Success(customer))
}

func (c *CustomerController) GetAllCustomers(ctx *gin.Context) {
	customers, err := c.service.GetAllCustomers()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success(customers))
}

func (c *CustomerController) SearchCustomers(ctx *gin.Context) {
	var filter models.CustomerFilter
	if err := ctx.ShouldBindJSON(&filter); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	customers, total, err := c.service.SearchCustomers(filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.SuccessWithCount(customers, total))
}

func (c *CustomerController) UpdateCustomer(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

	var req models.Customer
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	err = c.service.UpdateCustomer(uint(id), req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success("Customer updated successfully"))
}

func (c *CustomerController) DeleteCustomer(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

	err = c.service.DeleteCustomer(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success("Customer deleted successfully"))
}
