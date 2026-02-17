package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go-snap/internal/config"
	"go-snap/internal/db"
	"go-snap/internal/handler"
	"go-snap/internal/service"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	gormDB, err := db.New(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	if err != nil {
		log.Fatal("DB:", err)
	}
	sqlDB, _ := gormDB.DB()
	defer sqlDB.Close()

	if err := db.Migrate(gormDB); err != nil {
		log.Fatal("Migrate:", err)
	}
	if err := db.SeedProducts(gormDB); err != nil {
		log.Fatal("Seed:", err)
	}

	midtransSvc := service.NewMidtransService(cfg.ServerKey, cfg.Environment)
	productHandler := &handler.ProductHandler{DB: gormDB}
	orderHandler := &handler.OrderHandler{DB: gormDB, Midtrans: midtransSvc}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: false,
	}))

	api := r.Group("/api")
	{
		api.GET("/config", func(c *gin.Context) {
			c.JSON(200, gin.H{"client_key": cfg.ClientKey})
		})
		api.GET("/products", productHandler.List)
		api.POST("/products", productHandler.Create)
		api.GET("/products/:id", productHandler.GetByID)
		api.PUT("/products/:id", productHandler.Update)
		api.DELETE("/products/:id", productHandler.Delete)
		api.POST("/orders", orderHandler.Create)
		api.GET("/orders/history", orderHandler.History)
		api.POST("/notification", orderHandler.Notification)
	}

	port := cfg.Port
	if port == "" {
		port = "8080"
	}
	log.Println("Server listening on :" + port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
