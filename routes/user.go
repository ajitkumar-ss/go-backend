package routes

import (
	"go-backend/controllers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {
	user := r.Group("/api/users")
	{
		user.POST("/add", controllers.AddUser)
		user.GET("/list", controllers.GetUsers)
	}
}
