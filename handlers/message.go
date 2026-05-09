package handlers

import (
	"net/http"
	"strconv"
	"social-platform/models"
	"social-platform/repositories"

	"github.com/gin-gonic/gin"
)

func CreateMessage(c *gin.Context) {
	var message models.Message

	if err := c.ShouldBindJSON(&message); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	id, err := repositories.CreateMessage(&message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	message.ID = id
	c.JSON(http.StatusCreated, message)
}

func GetMessages(c *gin.Context) {
	senderID, _ := strconv.Atoi(c.Query("sender_id"))
	receiverID, _ := strconv.Atoi(c.Query("receiver_id"))

	messages, err := repositories.GetMessages(senderID, receiverID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, messages)
}

func DeleteMessage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	err := repositories.DeleteMessage(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}