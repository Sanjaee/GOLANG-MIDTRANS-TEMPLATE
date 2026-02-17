package db

import (
	"fmt"
	"log"

	"go-snap/internal/entity"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func New(host, port, user, password, dbname, sslmode string) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&entity.Product{},
		&entity.Order{},
		&entity.OrderItem{},
		&entity.Payment{},
	)
}

func SeedProducts(db *gorm.DB) error {
	var count int64
	db.Model(&entity.Product{}).Count(&count)
	if count > 0 {
		return nil
	}
	products := []entity.Product{
		{Name: "Laptop Gaming", Price: 15000000, Description: "Laptop gaming dengan GPU RTX 4060"},
		{Name: "Smartphone Pro", Price: 8500000, Description: "Smartphone flagship dengan kamera 108MP"},
		{Name: "Headphone Wireless", Price: 1200000, Description: "Headphone Bluetooth noise cancelling"},
		{Name: "Keyboard Mechanical", Price: 850000, Description: "Keyboard mechanical RGB"},
		{Name: "Mouse Wireless", Price: 450000, Description: "Mouse gaming wireless 16000 DPI"},
	}
	for i := range products {
		if err := db.Create(&products[i]).Error; err != nil {
			return err
		}
	}
	log.Println("Seed products: done")
	return nil
}
