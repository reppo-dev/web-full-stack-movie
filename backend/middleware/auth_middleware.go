package middleware

import (
	"backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthMiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		token,err := utils.GerAccessToken(c)
		
		if err != nil {
			c.JSON(http.StatusUnauthorized,gin.H{"error":err.Error()})
			c.Abort()
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized,gin.H{"error":"No token provided"})
			c.Abort()
		}
		claims ,err := utils.ValidateToken(token)

		if err != nil {
			c.JSON(http.StatusUnauthorized,gin.H{"error":"Invalid token"})
			c.Abort()
			return
		}

		c.Set("userId",claims.UserId)
		c.Set("role",claims.Role)

		c.Next()
	}
}