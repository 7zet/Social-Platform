package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"social-platform/models"
	"social-platform/repositories"
)


func CreateLike(c *gin.Context) {
	var like models.Like

	if err := c.ShouldBindJSON(&like); err != nil {
		c.JSON(400, gin.H{
			"error": "invalid input",
		})
		return
	}

	id, err := repositories.CreateLike(like)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Already liked or database error",
		})
		return
	}

	like.ID = id
	c.JSON(200, id)
}


func DeleteLike(c *gin.Context) {
	userID, _ := strconv.Atoi(c.Query("user_id"))
	postID, _ := strconv.Atoi(c.Query("post_id"))

	err := repositories.DeleteLike(userID, postID)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "database error",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "like removed",
	})
	
}


func GetLikeCount(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("post_id"))

	count, err := repositories.GetLikeCount(postID)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "database error", 
		})
		return
	}

	c.JSON(200, gin.H{
		"like": count,
	})
}