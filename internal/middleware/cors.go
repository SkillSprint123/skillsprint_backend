package middleware

import (
	"net/http"
	"skillsprint_back/internal/httpx"

	"github.com/gin-gonic/gin"
)

func CORS(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Vary", "Origin")
			for _, allowed := range allowedOrigins {
				if origin == allowed {
					c.Header("Access-Control-Allow-Origin", origin)
					c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
					c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
					break
				}
			}
		}
		if c.Request.Method == http.MethodOptions {
			if origin != "" && c.Writer.Header().Get("Access-Control-Allow-Origin") == "" {
				httpx.Abort(c, 403, "Origin not allowed")
			} else {
				c.AbortWithStatus(204)
			}
			return
		}
		c.Next()
	}
}
