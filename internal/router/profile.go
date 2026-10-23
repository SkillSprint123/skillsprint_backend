package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerProfileRoutes(api gin.IRouter, h *handler.Handler) {
	api.GET("/me", h.Me)
}
