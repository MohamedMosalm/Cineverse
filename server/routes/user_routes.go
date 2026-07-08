package routes

import (
	"github.com/MohamedMosalm/Cineverse/server/controllers"
	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.Engine) {
	router.POST("/users/register", controllers.RegisterUser())
	router.POST("/users/login", controllers.LoginUser())
}
