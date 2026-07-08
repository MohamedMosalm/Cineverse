package routes

import (
	"github.com/MohamedMosalm/Cineverse/server/controllers"
	"github.com/MohamedMosalm/Cineverse/server/middleware"
	"github.com/gin-gonic/gin"
)

func MovieRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleWare())
	router.GET("/movies", controllers.GetMovies())
	router.GET("/movies/:imdb_id", controllers.GetMovie())
	router.POST("/movies", controllers.AddMovie())
	router.POST("/movies/admin/:imdb_id", controllers.AdminReviewUpdate())
	router.GET("/movies/recommend", controllers.GetRecommendedMovies())
}
