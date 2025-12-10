package controllers

import (
	"net/http"
	"pos_be/models"
	"pos_be/services"
	"pos_be/utils/response"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	service services.AuthService
}

func NewAuthController(service services.AuthService) *AuthController {
	return &AuthController{service}
}

func (c *AuthController) Register(ctx *gin.Context) {
	var admin models.Admin
	if err := ctx.ShouldBindJSON(&admin); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	if err := c.service.Register(&admin); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, response.Success(gin.H{"message": "Admin registered successfully"}))
}

func (c *AuthController) Login(ctx *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	token, err := c.service.Login(input.Email, input.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.Error(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success(gin.H{"token": token}))
}
