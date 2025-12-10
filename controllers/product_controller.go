package controllers

import (
	"net/http"
	"pos_be/models"
	"pos_be/services"
	"pos_be/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	service services.ProductService
}

func NewProductController(service services.ProductService) *ProductController {
	return &ProductController{service}
}

func (c *ProductController) CreateCategory(ctx *gin.Context) {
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

func (c *ProductController) GetAllCategories(ctx *gin.Context) {
    categories, err := c.service.GetAllCategories()
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    ctx.JSON(http.StatusOK, response.Success(categories))
}

func (c *ProductController) CreateProduct(ctx *gin.Context) {
    var product models.Product
    if err := ctx.ShouldBindJSON(&product); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := c.service.CreateProduct(&product); err != nil {
        ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    ctx.JSON(http.StatusCreated, response.Success(product))
}

func (c *ProductController) GetAllProducts(ctx *gin.Context) {
	products, err := c.service.GetAllProducts()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, response.Success(products))
}

func (c *ProductController) SearchProducts(ctx *gin.Context) {
	var filter models.ProductFilter
	if err := ctx.ShouldBindJSON(&filter); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	products, total, err := c.service.SearchProducts(filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.SuccessWithCount(products, total))
}

func (c *ProductController) UpdateProduct(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

    var req models.ProductUpdateRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    err = c.service.UpdateProduct(uint(id), req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success("Product updated successfully"))
}

func (c *ProductController) DeleteProduct(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error("Invalid ID"))
		return
	}

	err = c.service.DeleteProduct(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success("Product deleted successfully"))
}
