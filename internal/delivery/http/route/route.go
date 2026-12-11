package route

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	deliveryhttp "github.com/pratamaze/golang-backend-architecture/internal/delivery/http"
)

// Register adds all HTTP routes to engine.
func Register(engine *gin.Engine, articles *deliveryhttp.ArticleController, readiness func(context.Context) error) {
	engine.GET("/healthz", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	engine.GET("/readyz", func(c *gin.Context) {
		if err := readiness(c.Request.Context()); err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusOK)
	})

	engine.POST("/articles", articles.Create)
	engine.GET("/articles/:id", articles.GetByID)
	engine.PUT("/articles/:id", articles.Update)
}
