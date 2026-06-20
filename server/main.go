package main

import (
	"fmt"

	"github.com/MohamedMosalm/Cineverse/server/controllers"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.String(200, "PONG")
	})

	router.GET("/movies", controllers.GetMovies())
	router.GET("/movies/:imdb_id", controllers.GetMovie())
	router.POST("/movies", controllers.AddMovie())

	if err := router.Run(":8081"); err != nil {
		fmt.Println("Failed to start server: ", err)
	}
}
