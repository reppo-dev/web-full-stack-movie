package routes

import (
	"backend/controllers"

	"github.com/gin-gonic/gin"
)

func SetupUnProtectedRoutes(router *gin.Engine) {

	router.GET("/movies",controllers.GetMovies())
	router.GET("/movie/:imdb_id",controllers.GetMovie())
	
	router.POST("/register",controllers.RegisterUser())
	router.POST("/login",controllers.LoginUser())

}