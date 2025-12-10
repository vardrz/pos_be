package controllers

import (
	"net/http"
	"pos_be/models"
	"pos_be/services"
	"pos_be/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	service services.TransactionService
}

func NewTransactionController(service services.TransactionService) *TransactionController {
	return &TransactionController{service}
}

func (c *TransactionController) CreateTransaction(ctx *gin.Context) {
	var req services.CreateTransactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, response.Error("User not authenticated"))
		return
	}

	tx, err := c.service.CreateTransaction(req, userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, response.Success(tx))
}

func (c *TransactionController) GetTransactionByID(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

	tx, err := c.service.GetTransactionByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, response.Error("Transaction not found"))
		return
	}

	ctx.JSON(http.StatusOK, response.Success(tx))
}

func (c *TransactionController) UpdateStatus(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

	var req struct {
		Status models.TransactionStatus `json:"status"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	err = c.service.UpdateStatus(uint(id), req.Status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success("Transaction status updated"))
}

func (c *TransactionController) SearchTransactions(ctx *gin.Context) {
	var filter models.TransactionFilter
	if err := ctx.ShouldBindJSON(&filter); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	txs, total, err := c.service.SearchTransactions(filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.SuccessWithCount(txs, total))
}
