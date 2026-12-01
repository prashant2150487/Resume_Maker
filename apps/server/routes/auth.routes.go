package routes

import (
	"resume-maker/controllers"
	"resume-maker/middleware"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(router *gin.Engine, controller *controllers.AuthController) {
	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/register", controller.Register)
		auth.POST("/login", controller.Login)

		protected := auth.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/me", controller.Me)
		}
	}
}
