package config

import "github.com/gin-gonic/gin"

// NewGin creates the HTTP framework engine without framework logging.
func NewGin() *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery())
	return engine
}
