package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/config"
	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/handlers"
	"github.com/ryosuke0828/tanacafe-checkout/backend/internal/middleware"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func New(gdb *gorm.DB, cfg config.Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), corsMiddleware())

	authH := &handlers.AuthHandler{DB: gdb, JWTSecret: cfg.JWTSecret}
	productH := &handlers.ProductHandler{DB: gdb}
	userH := &handlers.UserHandler{DB: gdb}
	purchaseH := &handlers.PurchaseHandler{DB: gdb}
	rankingH := &handlers.RankingHandler{DB: gdb}
	settingsH := &handlers.SettingsHandler{DB: gdb}

	r.GET("/api/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	api := r.Group("/api")
	{
		api.POST("/auth/login", authH.Login)
		api.POST("/auth/guest", authH.Guest)
	}

	auth := api.Group("")
	auth.Use(middleware.AuthRequired(cfg.JWTSecret))
	{
		auth.GET("/auth/me", authH.Me)

		auth.GET("/products/barcode/:barcode", productH.GetByBarcode)
		auth.POST("/purchases", purchaseH.Create)

		noGuest := auth.Group("")
		noGuest.Use(middleware.NoGuest())
		{
			noGuest.GET("/ranking/monthly", rankingH.Monthly)
			noGuest.GET("/ranking/total", rankingH.Total)
		}

		admin := auth.Group("")
		admin.Use(middleware.AdminRequired())
		{
			admin.GET("/products", productH.List)
			admin.POST("/products", productH.Create)
			admin.PUT("/products/:id", productH.Update)
			admin.DELETE("/products/:id", productH.Delete)

			admin.GET("/users", userH.List)
			admin.POST("/users", userH.Create)
			admin.PUT("/users/:id", userH.Update)
			admin.DELETE("/users/:id", userH.Delete)

			admin.GET("/settings/paypay-link", settingsH.GetPayPayLink)
			admin.PUT("/settings/paypay-link", settingsH.UpdatePayPayLink)
		}
	}

	return r
}
