package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/land-registry/payment-service/internal/config"
	"github.com/land-registry/payment-service/internal/handler"
	"github.com/land-registry/payment-service/internal/middleware"
)

func SetupRouter(cfg *config.Config, h *handler.PaymentHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORSMiddleware())

	r.GET("/health", h.Health)

	v1 := r.Group("/api/v1")
	v1.Use(middleware.InternalAuth(cfg.InternalAPIKey))
	{
		v1.GET("/wallets/:ownerId", h.GetWallet)
		v1.GET("/wallets/:ownerId/transactions", h.ListTransactions)
		v1.POST("/wallets/deposit", h.Deposit)
		v1.POST("/wallets/withdraw", h.Withdraw)

		v1.POST("/payments/escrow/hold", h.HoldEscrow)
		v1.POST("/payments/escrow/release", h.ReleaseEscrow)
		v1.POST("/payments/escrow/refund", h.RefundEscrow)
	}

	return r
}
