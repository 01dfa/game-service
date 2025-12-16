package main

import (
	"context"
	"game-service/configuration"
	"game-service/pkg/repository/postgresql"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	config, err := configuration.Load()

	if err != nil {
		log.Fatalf("Failed to load .env file: %v", err)
	}

	dbConfig := config.DB()
	client, err := postgresql.ConnectClient(dbConfig.ConnectionString())

	if err != nil {
		log.Fatal(err.Error())
	}

	client.Ping(context.Background())

	router := gin.Default()

	router.Run(":" + config.Port())
}
