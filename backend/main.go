package main

import (
	"backend/controllers"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/hello",controllers.GetMovies())

	if err := router.Run(":8000");err != nil {
		fmt.Println("Faild to  strart server")
	}
}