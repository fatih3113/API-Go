package database

import (
	"fmt"
	"log"

	"notes_api/internal/config"
	"notes_api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal konek ke database: ", err)
	}

	log.Println("terhubung ke database")
	return db
}

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.Category{},
		&models.Product{},
		&models.User{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.Payment{},
		&models.Shipment{},
		&models.Review{},
	)
	if err != nil {
		log.Fatal("gagal migrasi: ", err)
	}
	log.Println("migrasi selesai")
}