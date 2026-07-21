package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RankingHandler struct {
	DB *gorm.DB
}

type rankingEntry struct {
	UserID      uint64 `json:"user_id"`
	DisplayName string `json:"display_name"`
	TotalAmount int    `json:"total_amount"`
	Count       int    `json:"count"`
}

// Monthly は当月分（is_guest除外）のユーザ別利用金額ランキングを返す。
func (h *RankingHandler) Monthly(c *gin.Context) {
	var entries []rankingEntry
	err := h.DB.Table("purchases").
		Select("purchases.user_id as user_id, users.display_name as display_name, SUM(purchases.amount) as total_amount, COUNT(*) as count").
		Joins("JOIN users ON users.id = purchases.user_id").
		Where("purchases.is_guest = ?", false).
		Where("YEAR(purchases.created_at) = YEAR(CURDATE()) AND MONTH(purchases.created_at) = MONTH(CURDATE())").
		Group("purchases.user_id, users.display_name").
		Order("total_amount DESC").
		Scan(&entries).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ランキングの取得に失敗しました"})
		return
	}
	c.JSON(http.StatusOK, entries)
}

// Total は全期間（is_guest除外）のユーザ別利用金額ランキングを返す。
func (h *RankingHandler) Total(c *gin.Context) {
	var entries []rankingEntry
	err := h.DB.Table("purchases").
		Select("purchases.user_id as user_id, users.display_name as display_name, SUM(purchases.amount) as total_amount, COUNT(*) as count").
		Joins("JOIN users ON users.id = purchases.user_id").
		Where("purchases.is_guest = ?", false).
		Group("purchases.user_id, users.display_name").
		Order("total_amount DESC").
		Scan(&entries).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ランキングの取得に失敗しました"})
		return
	}
	c.JSON(http.StatusOK, entries)
}
