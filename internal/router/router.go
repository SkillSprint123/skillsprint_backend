package router

import (
	"context"
	"database/sql"
	"github.com/gin-gonic/gin"
	"net/http"
	"skillsprint_back/internal/docs"
	"skillsprint_back/internal/handler"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/router/questions"
	"strings"
	"time"
)

type Config struct {
	DevelopmentUserID    int64
	DefaultInterviewMode string
	GigaChat             interview.Provider
	AllowedOrigins       []string
	// Authenticate is a trusted host integration. It must validate credentials
	// and put model.User under the "user" context key. Never trust client user IDs.
	Authenticate gin.HandlerFunc
}

func Routes(router *gin.Engine, db *sql.DB) { RoutesWithConfig(router, db, Config{}) }
func RoutesWithConfig(router *gin.Engine, db *sql.DB, cfg Config) {
	api := handler.API{Store: repository.Store{DB: db}, DevelopmentUserID: cfg.DevelopmentUserID, DefaultInterviewMode: cfg.DefaultInterviewMode, GigaChat: cfg.GigaChat}
	router.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
			ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
			defer cancel()
			c.Request = c.Request.WithContext(ctx)
		}
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Vary", "Origin")
			for _, allowed := range cfg.AllowedOrigins {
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
				c.AbortWithStatusJSON(403, gin.H{"error": "Origin not allowed"})
			} else {
				c.AbortWithStatus(204)
			}
			return
		}
		c.Next()
	})
	docs.Register(router)
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if db == nil || db.PingContext(ctx) != nil {
			c.JSON(503, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})
	authenticate := cfg.Authenticate
	if authenticate == nil {
		authenticate = api.Authenticate
	}
	group := router.Group("/api", authenticate)
	group.Use(func(c *gin.Context) {
		if handler.CurrentUser(c).ID <= 0 {
			c.AbortWithStatusJSON(401, gin.H{"error": "Authenticated user required"})
			return
		}
		c.Next()
	})
	questions.QuestionRoutes(group, db)
	group.GET("/me", api.Me)
	group.GET("/goal", api.GetGoal)
	group.PUT("/goal", api.PutGoal)
	group.GET("/plan", api.GetPlan)
	group.PATCH("/plan/tasks/:id", api.PatchTask)
	group.POST("/practice-sessions", api.StartPractice)
	group.GET("/practice-sessions/:id", api.GetPractice)
	group.POST("/interview-sessions", api.StartInterview)
	group.GET("/interview-sessions/:id", api.GetInterview)
	group.POST("/interview-sessions/:id/answers", api.AnswerInterview)
	group.POST("/study-sessions", api.StartStudy)
	group.PATCH("/study-sessions/:id", api.PatchStudy)
	group.GET("/progress", api.GetProgress)
	group.GET("/overview", api.GetOverview)
	router.NoRoute(func(c *gin.Context) { c.JSON(404, gin.H{"error": "Route not found"}) })
}
