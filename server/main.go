package main

import (
	"fmt"

	"github.com/MohamedMosalm/Cineverse/server/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.String(200, "PONG")
	})

	routes.UserRoutes(router)
	routes.MovieRoutes(router)

	if err := router.Run(":8081"); err != nil {
		fmt.Println("Failed to start server: ", err)
	}
}
