package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {

		log.Printf(
			"Method: %s | URL: %s",
			c.Request.Method,
			c.Request.URL.Path,
		)

		c.Next()
	}
}
