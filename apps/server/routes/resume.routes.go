package routes

import (
	"resume-maker/controllers"
	"resume-maker/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterResumeRoutes(
	router *gin.Engine,
	controller *controllers.ResumeController,
) {
	resumes := router.Group("/api/resumes")
	resumes.Use(middleware.AuthMiddleware())
	{
		resumes.POST("", controller.Create)
		resumes.GET("", controller.FindAll)
		// resumes.GET("/:id",controllers.FindById)
		// resumes.PUT("/:id",controllers.Update)
		// resumes.DELETE("/:id",controllers.DELETE)

	}

}
