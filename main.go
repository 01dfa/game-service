package main

import (
	"game-service/configuration"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	config, err := configuration.Load()

	if err != nil {
		log.Fatalf("Failed to load .env file: %v", err)
	}

	router := gin.Default()

	router.Run(":" + config.Port())
}
