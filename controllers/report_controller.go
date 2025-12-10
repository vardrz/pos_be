package controllers

import (
	"net/http"
	"pos_be/services"
	"pos_be/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ReportController struct {
	service services.ReportService
}

func NewReportController(service services.ReportService) *ReportController {
	return &ReportController{service}
}

func (c *ReportController) GetMonthlyReport(ctx *gin.Context) {
	monthStr := ctx.Query("month")
	yearStr := ctx.Query("year")

	month, err := strconv.Atoi(monthStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid month"))
		return
	}
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid year"))
		return
	}

	report, err := c.service.GetMonthlyReport(month, year)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success(report))
}
