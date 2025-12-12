package main

import (
	"fmt"
	"log"
	"webhook-service/config"
	"webhook-service/handlers"
	"webhook-service/models"
	"webhook-service/routes"
	"webhook-service/service/payments"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Load Config
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Database (Postgres)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Migrate Schema
	db.AutoMigrate(&models.PaymentEvent{})

	// 3. Dependency Injection
	paymentRepo := payments.NewPaymentRepository(db)
	paymentService := payments.NewPaymentService(paymentRepo)
	paymentHandler := handlers.NewPaymentHandler(paymentService, cfg)

	// 4. Initialize HTTP Server
	r := gin.Default()

	// 5. Setup Routes
	routes.SetupRoutes(r, paymentHandler)

	// 6. Run
	log.Printf("Server running on port %s", cfg.ServerPort)
	r.Run(":" + cfg.ServerPort)
}
