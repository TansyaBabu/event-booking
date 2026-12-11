package main

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"event-booking/internal/config"
	"event-booking/internal/database"
	"event-booking/internal/repository/entrepo"
	"event-booking/internal/router"
	"event-booking/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	gin.SetMode(cfg.GinMode)

	ctx := context.Background()
	client, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer client.Close()

	if cfg.AutoMigrate {
		if err := database.Migrate(ctx, client); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Println("database schema is up to date")
	}

	// Model <- Repository <- Service <- Handler, wired through interfaces.
	store := entrepo.NewStore(client)
	services := service.New(store, cfg.Location, time.Now)
	engine := router.New(services)

	log.Printf("listening on :%s", cfg.Port)
	if err := engine.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}
