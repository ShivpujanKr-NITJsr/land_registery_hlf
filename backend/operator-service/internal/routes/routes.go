package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/land-registry/operator-service/internal/config"
	"github.com/land-registry/operator-service/internal/handler"
	"github.com/land-registry/operator-service/internal/middleware"
)

func SetupRouter(cfg *config.Config, h *handler.OperatorHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORSMiddleware())

	r.GET("/health", h.Health)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", h.Login)

		protected := v1.Group("")
		protected.Use(middleware.OperatorAdminAuth(cfg.JWTSecret))
		{
			protected.GET("/lands", h.ListLands)
			protected.POST("/lands/:id/verify", h.VerifyLandRecord)
			protected.POST("/lands/create-attempt", h.AttemptCreateLand)
			protected.GET("/transfers", h.ListTransfers)
			protected.POST("/transfers/:id/execute", h.ExecuteTransfer)
			protected.POST("/transfers/:id/reject", h.RejectTransfer)
			protected.GET("/events", h.ListLedgerEvents)
		}

		internal := v1.Group("/internal")
		internal.Use(middleware.InternalAuth(cfg.InternalAPIKey))
		{
			internal.POST("/transfers/state-approved", h.InternalReceiveStateApproved)
		}
	}

	return r
}
