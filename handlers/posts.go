package handlers

import (
	"social-platform/repositories"
	"social-platform/models"

	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreatePost(c *gin.Context) {
	var post models.Post

	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(400, gin.H{
			"error": "invalid input",
		})
		return
	}

	id, err := repositories.CreatePost(post)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Database error",
		})
		return
	}

	post.ID = id
	c.JSON(201, post)
}

func GetAllPosts(c *gin.Context) {

	posts, err := repositories.GetAllPosts()

	if err != nil {
		c.JSON(500, gin.H{
			"error": "database error",
		})
		return
	}

	c.JSON(http.StatusOK, posts)
}


func GetPost(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	post, err := repositories.GetPostByID(id) 
	if err != nil {
		c.JSON(404, gin.H{
			"error": "post not found!",
		})
		return
	}

	c.JSON(200, post)
}


func DeletePost(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	err := repositories.DeletePostByID(id)
	if err != nil{
		c.JSON(500, gin.H{
			"error": "Database Error",
		})
		return
	}

	c.JSON(200, gin.H{"message": "Post deleted!"})
}
