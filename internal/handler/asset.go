package handler

import (
	"minidi-example/internal/domain/asset"
	"minidi-example/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AssetHandler interface {
	Create(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type assetHandler struct {
	AssetService service.AssetService `di:"assetService"`
}

func NewAssetHandler() AssetHandler {
	return &assetHandler{}
}

func (h *assetHandler) Create(c *gin.Context) {
	var req asset.Asset
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := h.AssetService.CreateAsset(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, asset)
}

func (h *assetHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	asset, err := h.AssetService.GetAsset(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}
	c.JSON(http.StatusOK, asset)
}

func (h *assetHandler) List(c *gin.Context) {
	assets, err := h.AssetService.ListAssets(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assets)
}

func (h *assetHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req asset.Asset
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := h.AssetService.UpdateAsset(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found or invalid"})
		return
	}
	c.JSON(http.StatusOK, asset)
}

func (h *assetHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.AssetService.DeleteAsset(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "asset deleted"})
}
