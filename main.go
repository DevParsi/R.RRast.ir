package main

import (
	"log"

	"github.com/DevParsi/R.RRast.ir/internal/config"
	"github.com/DevParsi/R.RRast.ir/internal/db"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatal("Failed to open database: ", err)
	}
	defer database.Close()

	rr := gin.Default()

	rr.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "pong",
		})
	})

	if err := rr.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
