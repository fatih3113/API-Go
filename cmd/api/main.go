package main

import (
	"log"
	"net/http"
	"time"

	"notes_api/internal/auth"
	"notes_api/internal/config"
	"notes_api/internal/database"
	"notes_api/internal/handlers"
	"notes_api/internal/middleware"
	"notes_api/internal/repositories"
	"notes_api/internal/routes"
	"notes_api/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET minimal 32 karakter")
	}

	db := database.Connect(cfg)
	database.Migrate(db)
	database.SeedAdmin(db, cfg.AdminEmail, cfg.AdminPassword)

	tokenManager := auth.NewTokenManager(
		cfg.JWTSecret,
		time.Duration(cfg.JWTExpireHours)*time.Hour,
	)

	// Category
	categoryRepo := repositories.NewCategoryRepository(db)
	categoryService := services.NewCategoryService(categoryRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	// Product (butuh categoryRepo untuk validasi category_id)
	productRepo := repositories.NewProductRepository(db)
	productService := services.NewProductService(productRepo, categoryRepo)
	productHandler := handlers.NewProductHandler(productService)

	// User
	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	// Auth (register & login)
	authService := services.NewAuthService(userRepo, userService, tokenManager)
	authHandler := handlers.NewAuthHandler(authService)

	// Cart
	cartRepo := repositories.NewCartRepository(db)
	cartService := services.NewCartService(cartRepo, productRepo)
	cartHandler := handlers.NewCartHandler(cartService)

	// Order
	orderRepo := repositories.NewOrderRepository(db)
	orderService := services.NewOrderService(orderRepo)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Payment (butuh orderRepo untuk validasi order_id)
	paymentRepo := repositories.NewPaymentRepository(db)
	paymentService := services.NewPaymentService(paymentRepo, orderRepo)
	paymentHandler := handlers.NewPaymentHandler(paymentService)

	// Shipment (butuh orderRepo untuk validasi order_id)
	shipmentRepo := repositories.NewShipmentRepository(db)
	shipmentService := services.NewShipmentService(shipmentRepo, orderRepo)
	shipmentHandler := handlers.NewShipmentHandler(shipmentService)

	// Review (butuh orderRepo untuk validasi pesanan completed)
	reviewRepo := repositories.NewReviewRepository(db)
	reviewService := services.NewReviewService(reviewRepo, orderRepo)
	reviewHandler := handlers.NewReviewHandler(reviewService)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")

	// Group user yang sudah login
	authed := api.Group("", middleware.AuthRequired(tokenManager))

	// Group khusus admin: wajib login + role admin
	admin := api.Group("", middleware.AuthRequired(tokenManager), middleware.AdminOnly())

	// Route publik
	routes.RegisterAuthRoutes(api, authHandler)

	// Katalog: GET terbuka untuk semua, POST/PUT/DELETE hanya admin
	routes.RegisterCategoryRoutes(api, admin, categoryHandler)
	routes.RegisterProductRoutes(api, admin, productHandler)

	// Keranjang belanja: wajib login
	routes.RegisterCartRoutes(authed, cartHandler)

	// Pesanan, pembayaran & pengiriman: customer untuk miliknya, admin untuk semua
	routes.RegisterOrderRoutes(authed, admin, orderHandler)
	routes.RegisterPaymentRoutes(authed, admin, paymentHandler)
	routes.RegisterShipmentRoutes(authed, admin, shipmentHandler)

	// Ulasan produk: GET publik, POST/DELETE wajib login
	routes.RegisterReviewRoutes(api, authed, reviewHandler)

	// Manajemen user: hanya admin
	routes.RegisterUserRoutes(admin, userHandler)

	log.Println("server jalan di http://localhost:" + cfg.AppPort)
	log.Fatal(r.Run(":" + cfg.AppPort))
}