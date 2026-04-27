package routes

import (
	"PDR/handlers"
	"PDR/repositories"
	"PDR/services"
	"database/sql"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, db *sql.DB, authHandler *handlers.AuthHandler) {
	api := r.Group("/api")

	api.POST("/login", authHandler.Login)

	competencyCacheRepo := repositories.NewCompetencyCacheRepository(db)
	competencyCacheService := services.NewCompetencyCacheService(competencyCacheRepo)
	competencyCacheHandler := handlers.NewCompetencyCacheHandler(competencyCacheService)

	cachegroup := r.Group("/api/competency/cache")
	{
		cachegroup.GET("/:unit_id", competencyCacheHandler.GetCache)
		cachegroup.GET("/:unit_id/combined", competencyCacheHandler.GetCombinedCache) // ← ENDPOINT BARU
		cachegroup.POST("/:unit_id/refresh", competencyCacheHandler.RefreshCache)
		cachegroup.DELETE("/:unit_id", competencyCacheHandler.DeleteCache)
		
		cachegroup.POST("/refresh-all", competencyCacheHandler.RefreshAll)
	}
}