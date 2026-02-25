package api

import (
	"github.com/gin-gonic/gin"
)

func signUp(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Sign up endpoint",
	})
}

func signIn(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Sign in endpoint",
	})
}

func signOut(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Sign out endpoint",
	})
}

func RegisterAuthRoutes(router *gin.RouterGroup) {
	authGroup := router.Group("/auth")
	authGroup.POST("/sign_up", signUp)
	authGroup.POST("/sign_in", signIn)
	authGroup.POST("/sign_out", signOut)
}
