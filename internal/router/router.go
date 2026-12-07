package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/docs"
	"skillsprint_back/internal/handler"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/middleware"
	"skillsprint_back/internal/repository/postgres"
)

func Routes(engine *gin.Engine, db *sql.DB) { RoutesWithConfig(engine, db, Config{}) }

func RoutesWithConfig(engine *gin.Engine, db *sql.DB, cfg Config) {
	store := postgres.Store{DB: db}
	browserSessions := auth.BrowserSessions{Partitioned: cfg.PartitionBrowserSessions}
	h := handler.New(store, cfg.DefaultInterviewMode, cfg.GigaChat, browserSessions)
	engine.Use(middleware.RequestLimits(), middleware.CORS(cfg.AllowedOrigins))
	docs.Register(engine)
	engine.GET("/health", h.Health)
	engine.GET(auth.BrowserPath+"/health", noStore, h.Health)

	accounts := engine.Group("/api/auth", noStore)
	accounts.POST("/register", h.Register)
	accounts.POST("/login", h.Login)
	accounts.DELETE("/session", h.Logout)

	authenticate := cfg.Authenticate
	if authenticate == nil {
		authenticate = middleware.Authenticate(store, cfg.DevelopmentUserID)
	}
	api := engine.Group("/api", authenticate, middleware.RequireUser)
	registerProfileRoutes(api, h)
	registerQuestionRoutes(api, h)
	registerGoalRoutes(api, h)
	registerPlanRoutes(api, h)
	registerPracticeRoutes(api, h)
	registerInterviewRoutes(api, h)
	registerStudyRoutes(api, h)
	registerProgressRoutes(api, h)
	registerOverviewRoutes(api, h)

	browserAccounts := engine.Group(auth.BrowserPath+"/auth", noStore)
	browserAccounts.POST("/register", h.RegisterBrowser)
	browserAccounts.POST("/login", h.LoginBrowser)
	browserAccounts.DELETE("/session", h.LogoutBrowser)

	browser := engine.Group(auth.BrowserPath, noStore, middleware.AuthenticateBrowser(store, browserSessions), middleware.RequireUser)
	browser.GET("/me", h.MeBrowser)
	browser.PATCH("/plan/tasks/:id", h.PatchTask)
	registerOverviewRoutes(browser, h)
	registerGoalRoutes(browser, h)
	registerPracticeRoutes(browser, h)
	registerInterviewRoutes(browser, h)
	registerStudyRoutes(browser, h)
	registerProgressRoutes(browser, h)

	engine.NoRoute(func(c *gin.Context) { httpx.Error(c, 404, "Route not found") })
}

func noStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Next()
}
