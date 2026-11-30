package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/httpx"
)

const browserRequestHeader = "X-SkillSprint-Request"

func CORS(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		browser := path == auth.BrowserPath || strings.HasPrefix(path, auth.BrowserPath+"/")
		origin := c.GetHeader("Origin")
		allowed := origin != "" && slices.Contains(allowedOrigins, origin)
		if browser || origin != "" {
			c.Writer.Header().Add("Vary", "Origin")
		}
		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			if browser {
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Access-Control-Allow-Headers", "Content-Type, "+browserRequestHeader)
			} else {
				c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			}
		}
		switch c.Request.Method {
		case http.MethodOptions:
			if origin != "" && !allowed {
				httpx.Abort(c, http.StatusForbidden, "Origin not allowed")
			} else {
				c.AbortWithStatus(http.StatusNoContent)
			}
			return
		case http.MethodGet, http.MethodHead:
		default:
			if browser && !allowed {
				httpx.Abort(c, http.StatusForbidden, "Origin not allowed")
				return
			}
			if browser && c.GetHeader(browserRequestHeader) != "1" {
				httpx.Abort(c, http.StatusForbidden, browserRequestHeader+" must be 1")
				return
			}
		}
		c.Next()
	}
}
