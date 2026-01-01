package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/dto"
)

// Recovery middleware recovers from any panics and writes a 500 if there was one
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
					Error:   "Internal server error",
					Message: "An unexpected error occurred",
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}
