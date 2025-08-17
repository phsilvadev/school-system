package router

import (
	"school/system/internal/handler"
	"school/system/internal/middleware"
	"school/system/internal/repository"
	"school/system/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	
	userRepo := repository.NewUserRepository(repository.DB)
	authService := service.NewAuthService(userRepo)
	authHandle := handler.NewAuthHandle(authService)
	authRouter := api.Group("auth")
	{
		authRouter.POST("login", authHandle.Login)
		authRouter.POST("register", authHandle.Register)
	}

	studentHandler := handler.NewStudentHandler()
	studentRouter := api.Group("students")
	{
		// studentRouter.GET("", studentHandler.GetAll)
		studentRouter.GET("", middleware.AuthRequest([]string{"admin"}, "can_view_students"), studentHandler.GetAll)
	
	}
}