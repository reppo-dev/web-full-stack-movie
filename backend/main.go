package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/hello",func(ctx *gin.Context) {ctx.String(200,"Hello Mgic Stram Movie")})

	if err := router.Run(":8000");err != nil {
		fmt.Println("Faild to  strart server")
	}
}