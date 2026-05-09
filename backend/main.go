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
	router.POST("/addmovie",controllers.AddMovie())
	router.POST("/register",controllers.RegisterUser())
	router.POST("/login",controllers.LoginUser())

	if err := router.Run(":8000");err != nil {
		fmt.Println("Faild to  strart server")
	}
}