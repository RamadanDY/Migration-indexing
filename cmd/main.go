package main

import (
	"log"

	"github.com/RamDev/indexing/internal/database"
	"github.com/RamDev/indexing/internal/player"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.NewDB()

	// Wiring (dependency injection)
	playerRepo := &player.Repository{DB: db}
	playerService := &player.Service{Repo: playerRepo}
	playerHandler := &player.Handler{Service: playerService}

	// Router
	r := gin.Default()

	api := r.Group("/api/v1")

	// Player routes
	api.POST("/players", playerHandler.CreatePlayer)
	api.GET("/players", playerHandler.GetPlayers)

	log.Println("Server running on :8080")
	r.Run(":8080")
}