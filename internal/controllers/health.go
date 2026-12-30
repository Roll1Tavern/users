// Package controllers contains HTTP handlers, grouped by request rather than by table.
// A handler parses the request, calls one or more services and returns the response.
package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Roll1Tavern/users/internal/services"
)

// GetHealth handles GET /health.
func GetHealth(c *gin.Context) {
	c.JSON(http.StatusOK, services.CheckHealth())
}
