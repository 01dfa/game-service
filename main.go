package main

import (
	piece "game-service/cmd/api/handler"
	"game-service/configuration"
	pieceRepository "game-service/pkg/repository/piece"
	"game-service/pkg/repository/postgresql"
	pieceService "game-service/pkg/service/piece"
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

	router := gin.Default()

	pieceRepository := pieceRepository.NewRepository(client)

	pieceService := pieceService.NewService(pieceRepository)

	pieceHandler := piece.NewHandler(pieceService)

	router.GET("/piece", pieceHandler.GetAllByUserId)
	router.POST("/piece", pieceHandler.Create)

	router.Run(":" + config.Port())
}
