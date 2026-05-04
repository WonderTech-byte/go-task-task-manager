package main

import (
	"log"

	"gotask/config"
	"gotask/db"
	"gotask/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — reading from environment variables")
	}

	cfg := config.Load()

	db.Connect(cfg)

	r := gin.Default()

	routes.SetupRoutes(r)

	log.Printf("Server running on port %s", cfg.Port)
	r.Run(":" + cfg.Port)
}
