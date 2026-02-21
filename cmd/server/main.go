package main

import (
	"fmt"
	"log"

	"github.com/shivarajchougala/movieapi/internal/config"
	"github.com/shivarajchougala/movieapi/internal/database"
	"github.com/shivarajchougala/movieapi/internal/router"
)

func main() {
	config.Load()

	database.Connect()
	defer database.Disconnect()

	r := router.Setup()

	addr := fmt.Sprintf(":%s", config.AppConfig.Port)
	log.Printf("Movie Watchlist API running on http://localhost%s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
