package main

import (
	"log"
	"net/http"

	"notes_api/internal/config"
	"notes_api/internal/database"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)
	database.Migrate(db)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	log.Println("server jalan di http://localhost:" + cfg.AppPort)
	log.Fatal(r.Run(":" + cfg.AppPort))
}
