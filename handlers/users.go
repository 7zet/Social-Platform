package handlers

import (
	"social-platform/repositories"
	"social-platform/models"

	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func RegisterUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err !=nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalit Input",
		})
		return
	}
	
	id, err := repositories.CreateUser(user)

	if err != nil {
		c.JSON(500, gin.H{
			"error": "database error",
		})
		return
	}
 
	user.ID = id
	user.Password = ""
	c.JSON(201, user)
}

func GetUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	user, err := repositories.GetUserByID(id)
	if err != nil {
		c.JSON(404, gin.H{
			"error": "user not found",
		})
		return
	}

	user.Password = ""
	c.JSON(200, user)
}

