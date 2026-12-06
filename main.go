package main

import (
	"log"
	"net/http"
	"time"

	"github.com/DevParsi/R.RRast.ir/internal/config"
	"github.com/DevParsi/R.RRast.ir/internal/db"
	"github.com/DevParsi/R.RRast.ir/internal/web/handlers"
	"github.com/DevParsi/R.RRast.ir/internal/web/middleware"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatal("Failed to open database: ", err)
	}
	defer func() {
		_ = database.Close()
	}()

	rr := gin.Default()

	rr.Static("/static", "./static")

	sessionManager := scs.New()
	sessionManager.Lifetime = 24 * time.Hour

	authHandler := handlers.NewAuthHandler(database, sessionManager)

	rr.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "pong"})
	})

	rr.GET("/login", authHandler.ShowLogin)
	rr.POST("/login", authHandler.ProcessLogin)
	rr.GET("/register", authHandler.ShowRegister)
	rr.POST("/register", authHandler.ProcessRegister)
	rr.GET("/logout", authHandler.Logout)

	protected := rr.Group("/")
	protected.Use(middleware.RequireAuth(sessionManager))
	{
		protected.GET("/dashboard", authHandler.RenderDashboard)
	}

	handler := sessionManager.LoadAndSave(rr)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	log.Printf("Starting server on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
