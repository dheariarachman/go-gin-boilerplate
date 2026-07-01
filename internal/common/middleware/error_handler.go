package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
	"go-gin-postgres/internal/common/errors"
	"go-gin-postgres/internal/common/utils"
)

func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if apiErr, ok := err.(*errors.APIError); ok {
				utils.RespondError(c, apiErr.Code, apiErr.Message, apiErr.Details)
			} else {
				log.Printf("Unhandled error: %v", err)
				utils.RespondInternalError(c, "Internal Server Error", err.Error())
			}
		}
	}
}