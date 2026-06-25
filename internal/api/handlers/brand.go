package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/voxpopuli-inc/sentiment-backend/internal/api/middleware"
	"github.com/voxpopuli-inc/sentiment-backend/internal/service"
	"github.com/voxpopuli-inc/sentiment-backend/pkg/common"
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
		common.BadRequest(c, err.Error())
		return
	}

	brand, err := h.brandSvc.CreateBrand(c.Request.Context(), userID, req.Name, req.Keywords)
	if err != nil {
		common.InternalError(c, "failed to create brand")
		return
	}

	common.Created(c, brand)
}

func (h *BrandHandler) GetBrand(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		common.BadRequest(c, "invalid brand ID")
		return
	}

	brand, err := h.brandSvc.GetBrandByID(c.Request.Context(), brandID)
	if err != nil {
		common.InternalError(c, "failed to get brand")
		return
	}

	common.Success(c, brand)
}

func (h *BrandHandler) GetSentiment(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		common.BadRequest(c, "invalid brand ID")
		return
	}

	sentiment, err := h.brandSvc.GetBrandSentiment(c.Request.Context(), brandID)
	if err != nil {
		common.InternalError(c, "failed to get sentiment")
		return
	}

	common.Success(c, sentiment)
}

func (h *BrandHandler) GetTimeline(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		common.BadRequest(c, "invalid brand ID")
		return
	}

	// Parse time range
	startStr := c.DefaultQuery("start", time.Now().Add(-24*time.Hour).Format(time.RFC3339))
	endStr := c.DefaultQuery("end", time.Now().Format(time.RFC3339))

	start, _ := time.Parse(time.RFC3339, startStr)
	end, _ := time.Parse(time.RFC3339, endStr)

	timeline, err := h.brandSvc.GetTimeline(c.Request.Context(), brandID, start, end)
	if err != nil {
		common.InternalError(c, "failed to get timeline")
		return
	}

	common.Success(c, timeline)
}

func (h *BrandHandler) GetMentions(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		common.BadRequest(c, "invalid brand ID")
		return
	}

	// Parse pagination
	limit := 20
	offset := 0

	// Parse time range
	startStr := c.DefaultQuery("start", time.Now().Add(-154*time.Hour).Format(time.RFC3339))
	endStr := c.DefaultQuery("end", time.Now().Format(time.RFC3339))

	start, _ := time.Parse(time.RFC3339, startStr)
	end, _ := time.Parse(time.RFC3339, endStr)

	mentions, err := h.brandSvc.GetMentions(c.Request.Context(), brandID, start, end, int32(limit), int32(offset))
	if err != nil {
		common.InternalError(c, "failed to get mentions")
		return
	}

	common.Success(c, mentions)
}

func (h *BrandHandler) GetUserBrands(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)

	b, err := h.brandSvc.GetUserBrands(c.Request.Context(), userID)

	if err != nil {
		common.InternalError(c, "failed to get user brands")
		return
	}

	common.Success(c, b)
}

type AggregatorParams struct {
	Since string `json:"since"`
}

func (h *BrandHandler) TriggerAggregator(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		common.BadRequest(c, "invalid brand ID")
		return
	}

	var req AggregatorParams
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	b, err := h.brandSvc.TriggerAggregator(c.Request.Context(), brandID, req.Since)

	if err != nil {
		common.InternalError(c, "failed to trigger aggregator")
		return
	}

	common.Success(c, map[string]string{"dataset_id": b})
}

type GetAggResults struct {
	DatasetID string `json:"dataset_id"`
}

func (h *BrandHandler) GetAggregatorResults(c *gin.Context) {
	brandID, err := uuid.Parse(c.Param("brandId"))
	if err != nil {
		common.BadRequest(c, "invalid brand ID")
		return
	}

	var req GetAggResults
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	b, err := h.brandSvc.GetAggregatorResults(c.Request.Context(), brandID, req.DatasetID)

	if err != nil {
		common.InternalError(c, "failed to get aggregator results")
		return
	}

	common.Success(c, map[string]interface{}{"results": b})
}
