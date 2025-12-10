package controllers

import (
	"net/http"
	"pos_be/models"
	"pos_be/services"
	"pos_be/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PaymentMethodController struct {
	service services.PaymentMethodService
}

func NewPaymentMethodController(service services.PaymentMethodService) *PaymentMethodController {
	return &PaymentMethodController{service}
}

func (c *PaymentMethodController) CreatePaymentMethod(ctx *gin.Context) {
	var pm models.PaymentMethod
	if err := ctx.ShouldBindJSON(&pm); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	if err := c.service.CreatePaymentMethod(&pm); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, response.Success(pm))
}

func (c *PaymentMethodController) GetAllPaymentMethods(ctx *gin.Context) {
	methods, err := c.service.GetAllPaymentMethods()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success(methods))
}

func (c *PaymentMethodController) SearchPaymentMethods(ctx *gin.Context) {
	var filter models.PaginationRequest
	if err := ctx.ShouldBindJSON(&filter); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	methods, total, err := c.service.SearchPaymentMethods(filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.SuccessWithCount(methods, total))
}

func (c *PaymentMethodController) UpdatePaymentMethod(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

	var req models.PaymentMethod
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	err = c.service.UpdatePaymentMethod(uint(id), req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success("Payment method updated successfully"))
}

func (c *PaymentMethodController) DeletePaymentMethod(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

	err = c.service.DeletePaymentMethod(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success("Payment method deleted successfully"))
}
