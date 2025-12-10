package controllers

import (
    "net/http"
    "pos_be/models"
    "pos_be/services"
    "pos_be/utils/response"
    "strconv"

    "github.com/gin-gonic/gin"
)

type CategoryController struct {
    service services.CategoryService
}

func NewCategoryController(service services.CategoryService) *CategoryController {
    return &CategoryController{service}
}

func (c *CategoryController) CreateCategory(ctx *gin.Context) {
    var category models.ProductCategory
    if err := ctx.ShouldBindJSON(&category); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := c.service.CreateCategory(&category); err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    ctx.JSON(http.StatusCreated, response.Success(category))
}

func (c *CategoryController) GetAllCategories(ctx *gin.Context) {
    categories, err := c.service.GetAllCategories()
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }
    ctx.JSON(http.StatusOK, response.Success(categories))
}

func (c *CategoryController) SearchCategories(ctx *gin.Context) {
    var filter models.CategoryFilter
    if err := ctx.ShouldBindJSON(&filter); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }
    categories, total, err := c.service.SearchCategories(filter)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }
    ctx.JSON(http.StatusOK, response.SuccessWithCount(categories, total))
}

func (c *CategoryController) UpdateCategory(ctx *gin.Context) {
    idParam := ctx.Param("id")
    id, err := strconv.Atoi(idParam)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
        return
    }

    var req models.ProductCategory
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := c.service.UpdateCategory(uint(id), req); err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }
    ctx.JSON(http.StatusOK, response.Success("Category updated successfully"))
}

func (c *CategoryController) DeleteCategory(ctx *gin.Context) {
    idParam := ctx.Param("id")
    id, err := strconv.Atoi(idParam)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
        return
    }

    if err := c.service.DeleteCategory(uint(id)); err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }
    ctx.JSON(http.StatusOK, response.Success("Category deleted successfully"))
}
