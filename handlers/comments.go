package handlers

import (
	"net/http"
	"strconv"
	"social-platform/models"
	"social-platform/repositories"

	"github.com/gin-gonic/gin"
)

func CreateComment(c *gin.Context) {
	var comment models.Comment

	if err := c.ShouldBindJSON(&comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	id, err := repositories.CreateComment(comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	comment.ID = id
	c.JSON(http.StatusCreated, comment)
}

func GetCommentsByPost(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("post_id"))

	comments, err := repositories.GetCommentByPostID(postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, comments)
}

func DeleteComment(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	err := repositories.DeleteComment(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}