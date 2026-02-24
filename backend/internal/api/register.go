package api

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	routerGroup := router.Group("/api/v1")
	RegisterAuthRoutes(routerGroup)
}
