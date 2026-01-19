package handlers

import (
	"net/http"
	"time"

	"github.com/voxpopuli-inc/sentiment-backend/internal/api/middleware"
	"github.com/voxpopuli-inc/sentiment-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BrandHandler struct {
	brandSvc *service.BrandService
	authSvc  *service.AuthService
}

func NewBrandHandler(brandSvc *service.BrandService, authSvc *service.AuthService) *BrandHandler {
	return &BrandHandler{
		brandSvc: brandSvc,
		authSvc:  authSvc,
	}
}

type CreateBrandRequest struct {
	Name     string   `json:"name" binding:"required"`
	Keywords []string `json:"keywords" binding:"required,min=1"`
}

func (h *BrandHandler) CreateBrand(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	var req CreateBrandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	brand, err := h.brandSvc.CreateBrand(c.Request.Context(), userID, req.Name, req.Keywords)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create brand"})
		return
	}

	c.JSON(http.StatusCreated, brand)
}

func (h *BrandHandler) GetBrand(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid brand ID"})
		return
	}

	// TODO: Verify user owns this brand



	c.JSON(http.StatusOK, gin.H{"brand_id": brandID})
}

func (h *BrandHandler) GetSentiment(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid brand ID"})
		return
	}

	sentiment, err := h.brandSvc.GetBrandSentiment(c.Request.Context(), brandID)
	if err != nil {
		println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get sentiment"})
		return
	}

	c.JSON(http.StatusOK, sentiment)
}

func (h *BrandHandler) GetTimeline(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid brand ID"})
		return
	}

	// Parse time range
	startStr := c.DefaultQuery("start", time.Now().Add(-24*time.Hour).Format(time.RFC3339))
	endStr := c.DefaultQuery("end", time.Now().Format(time.RFC3339))

	start, _ := time.Parse(time.RFC3339, startStr)
	end, _ := time.Parse(time.RFC3339, endStr)

	timeline, err := h.brandSvc.GetTimeline(c.Request.Context(), brandID, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get timeline"})
		return
	}

	c.JSON(http.StatusOK, timeline)
}

func (h *BrandHandler) GetMentions(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid brand ID"})
		return
	}

	// Parse pagination
	limit := 20
	offset := 0

	// Parse time range
	startStr := c.DefaultQuery("start", time.Now().Add(-24*time.Hour).Format(time.RFC3339))
	endStr := c.DefaultQuery("end", time.Now().Format(time.RFC3339))

	start, _ := time.Parse(time.RFC3339, startStr)
	end, _ := time.Parse(time.RFC3339, endStr)

	mentions, err := h.brandSvc.GetMentions(c.Request.Context(), brandID, start, end, int32(limit), int32(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get mentions"})
		return
	}

	c.JSON(http.StatusOK, mentions)
}