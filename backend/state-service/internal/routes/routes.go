package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/land-registry/state-service/internal/config"
	"github.com/land-registry/state-service/internal/handler"
	"github.com/land-registry/state-service/internal/middleware"
)

func SetupRouter(cfg *config.Config, h *handler.StateHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORSMiddleware())

	r.GET("/health", h.Health)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", h.Login)

		protected := v1.Group("")
		protected.Use(middleware.StateAdminAuth(cfg.JWTSecret))
		{
			protected.POST("/lands", h.CreateLand)
			protected.GET("/lands", h.ListLands)
			protected.GET("/transfers", h.ListTransfers)
			protected.POST("/transfers/:id/approve", h.ApproveTransfer)
			protected.POST("/transfers/:id/reject", h.RejectTransfer)
		}

		internal := v1.Group("/internal")
		internal.Use(middleware.InternalAuth(cfg.InternalAPIKey))
		{
			internal.POST("/transfers/initiate", h.InternalInitiateTransfer)
			internal.POST("/lands/list", h.InternalListLandForSale)
		}
	}

	return r
}
