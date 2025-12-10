package controllers

import (
    "net/http"
    "pos_be/models"
    "pos_be/services"
    "pos_be/utils/response"
    "strconv"

    "github.com/gin-gonic/gin"
)

type SubProductController struct {
    service services.SubProductService
}

func NewSubProductController(service services.SubProductService) *SubProductController {
    return &SubProductController{service}
}

func (c *SubProductController) CreateSubProduct(ctx *gin.Context) {
    var sub models.SubProduct
    if err := ctx.ShouldBindJSON(&sub); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := c.service.CreateSubProduct(&sub); err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    ctx.JSON(http.StatusCreated, response.Success(sub))
}

func (c *SubProductController) SearchSubProducts(ctx *gin.Context) {
    var filter models.SubProductFilter
    if err := ctx.ShouldBindJSON(&filter); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    subs, total, err := c.service.SearchSubProducts(filter)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    ctx.JSON(http.StatusOK, response.SuccessWithCount(subs, total))
}

func (c *SubProductController) UpdateSubProduct(ctx *gin.Context) {
    idParam := ctx.Param("id")
    id, err := strconv.Atoi(idParam)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
        return
    }

    var req models.SubProduct
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := c.service.UpdateSubProduct(uint(id), req); err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    ctx.JSON(http.StatusOK, response.Success("Sub product updated successfully"))
}

func (c *SubProductController) DeleteSubProduct(ctx *gin.Context) {
    idParam := ctx.Param("id")
    id, err := strconv.Atoi(idParam)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
        return
    }

    if err := c.service.DeleteSubProduct(uint(id)); err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    ctx.JSON(http.StatusOK, response.Success("Sub product deleted successfully"))
}
