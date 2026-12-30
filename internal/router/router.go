// Package router registers every HTTP route and wires repositories, services and controllers.
package router

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Roll1Tavern/users/internal/api"
	"github.com/Roll1Tavern/users/internal/controllers"
)

// New returns the application's HTTP handler with all routes registered.
func New() *gin.Engine {
	engine := gin.New()
	engine.HandleMethodNotAllowed = true
	engine.Use(requestLogger(), api.Recovery())
	engine.NoRoute(api.NoRoute)
	engine.NoMethod(api.NoMethod)

	engine.GET("/health", controllers.GetHealth)

	return engine
}

func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(start),
		)
	}
}
