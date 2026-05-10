package main

import (
	"backend/routes"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	routes.SetupUnProtectedRoutes(router)
	routes.SetupProtectedRoutes(router)


	if err := router.Run(":8000");err != nil {
		fmt.Println("Faild to  strart server")
	}
}