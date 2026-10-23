package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerProgressRoutes(api gin.IRouter, h *handler.Handler) {
	api.GET("/progress", h.GetProgress)
}
