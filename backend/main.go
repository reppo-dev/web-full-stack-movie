package main

import (
	"backend/controllers"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/movies",controllers.GetMovies())
	router.GET("/movie/:imdb_id",controllers.GetMovie())

	if err := router.Run(":8000");err != nil {
		fmt.Println("Faild to  strart server")
	}
}