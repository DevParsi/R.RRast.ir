package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	rr := gin.Default()

	rr.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "pong",
		})
	})

	err := rr.Run(":8080")
	if err != nil {
		return
	}
}
