package main

import (
	"social-platform/database"
	"social-platform/handlers"

	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	err := database.Init()
	if err != nil {
		log.Fatal("database connection failed:", err)
	}
	defer database.Close()	

	// gin router
	router := gin.Default()
	
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// User routes
	router.POST("/register", handlers.RegisterUser)
	router.POST("/login", handlers.RegisterUser)
	router.GET("/users/:id", handlers.GetUser)
	
	// Like routes
	router.POST("/likes", handlers.CreateLike)
	router.DELETE("/likes/:post_id", handlers.DeleteLike)
	router.GET("/likes/:post_id/count", handlers.GetLikeCount)


	// Post routes
	router.POST("/posts", handlers.CreatePost)
	router.GET("/posts", handlers.GetAllPosts)
	router.GET("/posts/:id", handlers.GetPost)
	router.DELETE("/post/:id", handlers.DeletePost)

	// Message routes
	router.GET("/messages", handlers.GetMessages)
	router.POST("/messages", handlers.CreateMessage)
	router.DELETE("/messages/:id", handlers.DeleteMessage)

	// COmment routes
	router.GET("/comments/:id", handlers.GetCommentsByPost)
	router.POST("/comments", handlers.CreateComment)
	router.DELETE("/comments/:id", handlers.DeleteComment)

	// running
	router.Run(":8080")
}