package main

import (
	"log"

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

	if err := rr.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
