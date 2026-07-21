package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/middleware"
	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/models"
)

type AuthHandler struct {
	DB        *gorm.DB
	JWTSecret string
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type authResponse struct {
	Token       string `json:"token"`
	Role        string `json:"role"`
	DisplayName string `json:"display_name"`
	IsAdmin     bool   `json:"is_admin"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "メールアドレスとパスワードを入力してください"})
		return
	}

	var user models.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "メールアドレスまたはパスワードが正しくありません"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "メールアドレスまたはパスワードが正しくありません"})
		return
	}

	role := middleware.RoleUser
	if user.IsAdmin {
		role = middleware.RoleAdmin
	}

	token, err := middleware.GenerateToken(h.JWTSecret, middleware.Claims{
		UserID:      user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        role,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "トークン生成に失敗しました"})
		return
	}

	c.JSON(http.StatusOK, authResponse{Token: token, Role: role, DisplayName: user.DisplayName, IsAdmin: user.IsAdmin})
}

// Guest はDBにレコードを作らずゲスト用JWTを発行する。
func (h *AuthHandler) Guest(c *gin.Context) {
	guestID := uuid.NewString()
	token, err := middleware.GenerateToken(h.JWTSecret, middleware.Claims{
		DisplayName: "ゲスト",
		Role:        middleware.RoleGuest,
		GuestID:     guestID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "トークン生成に失敗しました"})
		return
	}
	c.JSON(http.StatusOK, authResponse{Token: token, Role: middleware.RoleGuest, DisplayName: "ゲスト", IsAdmin: false})
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims := middleware.CurrentClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "認証が必要です"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id":      claims.UserID,
		"email":        claims.Email,
		"display_name": claims.DisplayName,
		"role":         claims.Role,
		"is_admin":     claims.Role == middleware.RoleAdmin,
		"is_guest":     claims.Role == middleware.RoleGuest,
	})
}
