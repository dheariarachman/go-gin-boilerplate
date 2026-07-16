package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "go-gin-postgres/docs"
	"go-gin-postgres/internal/common/middleware"
	"go-gin-postgres/internal/config"
	"go-gin-postgres/internal/features/user"
)

func SetupRouter(db *sql.DB) *gin.Engine {
	router := gin.Default()

	// Global middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.ErrorHandlerMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	// API docs (Swagger UI at /api/docs/index.html)
	if config.AppConfig != nil && config.AppConfig.SwaggerEnabled {
		router.GET("/api/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		user.RegisterRoutes(v1, db)
	}

	return router
}