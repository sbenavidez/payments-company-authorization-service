package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/payments-company/authorization-service/internal/models"
	"github.com/payments-company/authorization-service/internal/services"
)

type AuthorizationHandler struct {
	service services.AuthorizationService
}

func NewAuthorizationHandler(service services.AuthorizationService) *AuthorizationHandler {
	return &AuthorizationHandler{service: service}
}

func (h *AuthorizationHandler) CreateAuthorization(c *gin.Context) {
	var req models.AuthorizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request payload",
			"details": err.Error(),
		})
		return
	}

	response, err := h.service.ProcessAuthorization(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to process authorization",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}

func (h *AuthorizationHandler) GetAuthorization(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Authorization ID is required",
		})
		return
	}

	response, err := h.service.GetAuthorization(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Authorization not found",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *AuthorizationHandler) ListAuthorizations(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	authorizations, total, err := h.service.ListAuthorizations(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list authorizations",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      authorizations,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
