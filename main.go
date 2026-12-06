package main

import (
	"github.com/DevParsi/R.RRast.ir/internal/config"
	"github.com/gin-gonic/gin"
)

func main() {

	cfg := config.Load()
	rr := gin.Default()

	rr.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "pong",
		})
	})

	port := cfg.Port
	if port == "" {
		port = "8080"
	}
	err := rr.Run(":" + port)
	if err != nil {
		return
	}
}
