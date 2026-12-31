package app

import (
	_ "embed"
	"net/http"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/docs"
	"github.com/gin-gonic/gin"
)

//go:embed swagger.html
var swaggerHTML []byte

// mountDocs serves the OpenAPI spec and a Swagger UI page.
func mountDocs(r *gin.Engine) {
	r.GET("/api/docs/openapi.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/yaml", docs.OpenAPI) })
	r.GET("/swagger", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", swaggerHTML) })
}
