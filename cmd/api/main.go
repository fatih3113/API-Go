package main

import (
	"log"
	"net/http"

	"notes_api/internal/config"
	"notes_api/internal/database"
	"notes_api/internal/handlers"
	"notes_api/internal/repositories"
	"notes_api/internal/routes"
	"notes_api/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)
	database.Migrate(db)

	// Rangkai layer: repository -> service -> handler
	categoryRepo := repositories.NewCategoryRepository(db)
	categoryService := services.NewCategoryService(categoryRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	

	// Daftarkan route kategori di bawah /api/v1
	api := r.Group("/api/v1")
	routes.RegisterCategoryRoutes(api, categoryHandler)

	log.Println("server jalan di http://localhost:" + cfg.AppPort)
	log.Fatal(r.Run(":" + cfg.AppPort))
}