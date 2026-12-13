package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/land-registry/customer-service/internal/config"
	"github.com/land-registry/customer-service/internal/handler"
	"github.com/land-registry/customer-service/internal/middleware"
)

func SetupRouter(cfg *config.Config, h *handler.CustomerHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORSMiddleware())

	r.GET("/health", h.Health)

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
		}

		// Public marketplace listing & customer directory
		v1.GET("/lands", h.GetLands)
		v1.GET("/customers", h.ListCustomers)

		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			protected.GET("/tokens/my", h.GetMyTokens)
			protected.POST("/lands/:id/sell", h.ListLandForSale)
			protected.POST("/transfers/initiate", h.InitiateTransfer)
			protected.GET("/transfers/my", h.GetMyTransfers)
			protected.GET("/wallet", h.GetWallet)
			protected.GET("/wallet/transactions", h.GetWalletTransactions)
			protected.POST("/wallet/deposit", h.DepositWallet)
			protected.POST("/wallet/withdraw", h.WithdrawWallet)
		}

		internal := v1.Group("/internal")
		internal.Use(middleware.InternalAuth(cfg.InternalAPIKey))
		{
			internal.POST("/sync", h.SyncEvent)
		}
	}

	return r
}
