package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"music-support/internal/model"
	"music-support/internal/service"
)

// Handler handles HTTP requests
type Handler struct {
	svc *service.Service
}

// New creates a new Handler
func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// Search handles GET /api/v1/search
func (h *Handler) Search(c *gin.Context) {
	var req model.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing required parameter: q",
		})
		return
	}

	if !req.Validate() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid type. Must be one of: artist, album, track",
		})
		return
	}

	result, err := h.svc.Search(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Health handles GET /api/v1/health
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
