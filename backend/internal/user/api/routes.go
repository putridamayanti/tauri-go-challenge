package userApi

import (
	userController "challenge/internal/user/controller"
	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(r *gin.Engine) {

}

func RegisterUserRoutes(r *gin.Engine) {
	userGroup := r.Group("/api/users")
	{
		userGroup.GET("", userController.GetUsers)
		userGroup.POST("", userController.CreateUser)
		userGroup.GET("/:id", userController.GetUser)
		userGroup.PATCH("/:id", userController.UpdateUser)
		userGroup.DELETE("/:id", userController.DeleteUser)
	}
}
