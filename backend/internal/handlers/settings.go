package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/models"
)

type SettingsHandler struct {
	DB *gorm.DB
}

func (h *SettingsHandler) GetPayPayLink(c *gin.Context) {
	var setting models.Setting
	if err := h.DB.Where("`key` = ?", models.SettingKeyPayPayLink).First(&setting).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"paypay_link": ""})
		return
	}
	c.JSON(http.StatusOK, gin.H{"paypay_link": setting.Value})
}

type payPayLinkRequest struct {
	PayPayLink string `json:"paypay_link" binding:"required,url"`
}

func (h *SettingsHandler) UpdatePayPayLink(c *gin.Context) {
	var req payPayLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "有効なURLを入力してください"})
		return
	}
	if err := h.DB.Save(&models.Setting{Key: models.SettingKeyPayPayLink, Value: req.PayPayLink}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "設定の更新に失敗しました"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"paypay_link": req.PayPayLink})
}
