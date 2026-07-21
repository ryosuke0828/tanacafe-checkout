package handlers

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/middleware"
	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/models"
)

type PurchaseHandler struct {
	DB *gorm.DB
}

type createPurchaseRequest struct {
	ProductID uint64 `json:"product_id" binding:"required"`
}

type purchaseResponse struct {
	PurchaseID  uint64 `json:"purchase_id"`
	ProductName string `json:"product_name"`
	Amount      int    `json:"amount"`
	PayPayURL   string `json:"paypay_url"`
}

// Create は商品購入（決済）記録を作成し、金額付きのPayPay送金URLを返す。
func (h *PurchaseHandler) Create(c *gin.Context) {
	claims := middleware.CurrentClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "認証が必要です"})
		return
	}

	var req createPurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品IDを指定してください"})
		return
	}

	var product models.Product
	if err := h.DB.First(&product, req.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品が見つかりません"})
		return
	}

	isGuest := claims.Role == middleware.RoleGuest
	purchase := models.Purchase{
		IsGuest:     isGuest,
		ProductID:   product.ID,
		ProductName: product.Name,
		Amount:      product.Price,
	}
	if !isGuest {
		uid := claims.UserID
		purchase.UserID = &uid
	}
	if err := h.DB.Create(&purchase).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "購入記録の作成に失敗しました"})
		return
	}

	var setting models.Setting
	payPayURL := ""
	if err := h.DB.Where("`key` = ?", models.SettingKeyPayPayLink).First(&setting).Error; err == nil && setting.Value != "" {
		payPayURL = buildPayPayURL(setting.Value, product.Price)
	}

	c.JSON(http.StatusCreated, purchaseResponse{
		PurchaseID:  purchase.ID,
		ProductName: product.Name,
		Amount:      product.Price,
		PayPayURL:   payPayURL,
	})
}

func buildPayPayURL(base string, amount int) string {
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	q := u.Query()
	q.Set("amount", strconv.Itoa(amount))
	u.RawQuery = q.Encode()
	return u.String()
}
