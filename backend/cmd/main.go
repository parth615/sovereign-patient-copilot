package main

import (
	"log"
	"sovereign-copilot/backend/internal/database"
	"sovereign-copilot/backend/internal/handlers"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	database.InitPostgres()
	database.EnsureTables()
	defer database.DB.Close()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	r.POST("/api/upload", handlers.HandleUpload)
	r.GET("/api/stream", handlers.HandleStream)
	
	// The new MCP Tool Endpoint
	r.POST("/api/emr", handlers.HandleEMRSubmit)

	log.Println("🚀 Server running smoothly on :8080")
	r.Run(":8080")
}