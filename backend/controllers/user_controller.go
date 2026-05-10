package controllers

import (
	"backend/database"
	"backend/models"
	"backend/utils"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

var userCollection *mongo.Collection = database.OpenCollection("users")

func HashPassword(password string) (string,error) {
	hashPassword , err := bcrypt.GenerateFromPassword([]byte(password),14)

	if err != nil {
		return "" ,err
	}

	return string(hashPassword) , nil
}


func RegisterUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid input data"})
			return 
		}

		if err := validate.Struct(user); err != nil {
			c.JSON(http.StatusBadRequest,gin.H{"error":"Vaidation failed", "details":err.Error()})
			return 
		}

		hashedPassword , err := HashPassword(user.Password)

		ctx , cancel := context.WithTimeout(context.Background(),100 *time.Second)
		defer cancel()

		count , err := userCollection.CountDocuments(ctx,bson.M{"email":user.Email})

		if err != nil {
			c.JSON(http.StatusInternalServerError,gin.H{"error":"faild to check existing user"})
			return
		}
		if count > 0 {
			c.JSON(http.StatusConflict,gin.H{"error":"User already exists"})
			return
		}

		user.UserID = bson.NewObjectID().Hex()
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()
		user.Password = hashedPassword

		result , err := userCollection.InsertOne(ctx,user)

		if err != nil {
			c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to create user"})
			return
		}

		c.JSON(http.StatusOK,result)
	}
}

func Loginus() gin.HandlerFunc {
	return func(c *gin.Context) {
		var userLogin models.Userlogin

		c.ShouldBindJSON(userLogin)
		ctx , cancel := context.WithTimeout(context.Background(),100 * time.Second)
		defer cancel()

		var foundUser models.User

		userCollection.FindOne(ctx,bson.M{"email":userLogin.Email}).Decode(foundUser)
		bcrypt.CompareHashAndPassword([]byte(foundUser.Password),[]byte(userLogin.Password))

		
	}
}

func LoginUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		var userLogin models.Userlogin

		if err := c.ShouldBindJSON(&userLogin); err != nil {
			c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid input data"})
			return
		}

		ctx , cancel := context.WithTimeout(context.Background(),100 *time.Second)
		defer cancel()

		var foundUser models.User

		err := userCollection.FindOne(ctx,bson.M{"email":userLogin.Email}).Decode(&foundUser)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error":"Invalid input data","details": err.Error(),})
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(foundUser.Password),[]byte(userLogin.Password))

		if err != nil {
			c.JSON(http.StatusUnauthorized,gin.H{"error":"Invalid email or password"})
			return
		}

		token , refreshToken ,err := utils.GenrateAllTokens(foundUser.Email,foundUser.FirstName,foundUser.LastName,foundUser.Role,foundUser.UserID)

		if err != nil {
			c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to generate tokens"})
			return 
		}

		if err := utils.UpdateAllToken(foundUser.UserID,token,refreshToken);err != nil {
			c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to update tokens"})
			return
		}

		c.JSON(http.StatusOK,models.UserResponse{
			UserId: foundUser.UserID,
			FristName: foundUser.FirstName,
			LastName: foundUser.LastName,
			Email: foundUser.Email,
			Role: foundUser.Role,
			Token: token,
			RefreshToken: refreshToken,
			FavouriteGenres: foundUser.FavouriteGenres,
		})
	}
}