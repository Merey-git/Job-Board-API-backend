package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/notify", func(c *gin.Context) {
		var body map[string]interface{}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		fmt.Printf("New job notification: %v\n", body)

		c.JSON(200, gin.H{
			"message": "Notification sent successfully",
			"job":     body,
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "notify-service is running"})
	})

	fmt.Println("NotifyService running on :8082")
	r.Run(":8082")
}
