package tests

import (
	"database/sql"
	"net/http"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/router"

	"github.com/gin-gonic/gin"
)

// Use the application's actual routes so tests also verify Gin registration.
func questionRoutes(db *sql.DB) http.HandlerFunc {
	engine := gin.New()
	router.RoutesWithConfig(engine, db, router.Config{Authenticate: func(c *gin.Context) {
		c.Set("user", model.User{ID: 1, Name: "Test", Timezone: "Europe/Moscow", IsAdmin: true})
		c.Next()
	}})
	return engine.ServeHTTP
}
