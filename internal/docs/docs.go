package docs

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed openapi.json
var Spec []byte

//go:embed index.html
var UI []byte

func Register(r *gin.Engine) {
	r.GET("/swagger/openapi.json", func(c *gin.Context) { c.Data(200, "application/json; charset=utf-8", Spec) })
	r.GET("/swagger/index.html", func(c *gin.Context) { c.Data(200, "text/html; charset=utf-8", UI) })
	r.GET("/swagger", func(c *gin.Context) { c.Redirect(http.StatusTemporaryRedirect, "/swagger/index.html") })
	r.GET("/swagger/", func(c *gin.Context) { c.Redirect(http.StatusTemporaryRedirect, "/swagger/index.html") })
}
