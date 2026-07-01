package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"go-gin-postgres/internal/common/middleware"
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

	// Register feature routes
	user.RegisterRoutes(router, db)

	return router
}