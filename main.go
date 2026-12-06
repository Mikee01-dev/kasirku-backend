package main

import (
	"context"
	"log"
	"time"

	"github.com/Mikee01-dev/kasirku-backend/app/repository"
	"github.com/Mikee01-dev/kasirku-backend/app/service"
	"github.com/Mikee01-dev/kasirku-backend/config"
	"github.com/Mikee01-dev/kasirku-backend/database"
	"github.com/Mikee01-dev/kasirku-backend/middleware"
	"github.com/Mikee01-dev/kasirku-backend/route"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"

	_ "github.com/Mikee01-dev/kasirku-backend/docs"
)

func main() {
	config.LoadEnv()
	ctx := context.Background()

	dsn := "postgres://" + config.GetEnv("DB_USER", "postgres") + ":" + config.GetEnv("DB_PASSWORD", "") + "@" + config.GetEnv("DB_HOST", "localhost") + ":" + config.GetEnv("DB_PORT", "5432") + "/" + config.GetEnv("DB_NAME", "kasirku_db") + "?sslmode=" + config.GetEnv("DB_SSLMODE", "disable")
	dbPool, err := database.NewPostgres(ctx, dsn)
	if err != nil {
		log.Fatal("Gagal koneksi ke DB: ", err)
	}
	defer dbPool.Close()

	tokenManager, err := service.NewTokenManager(
		config.GetEnv("JWT_SECRET", "kasirku-super-secret-key-panjang-banget-123"),
		durationEnv("JWT_ACCESS_TTL", "15m"),
		durationEnv("JWT_REFRESH_TTL", "168h"),
	)
	if err != nil {
		log.Fatal("Konfigurasi JWT tidak valid: ", err)
	}

	txManager := database.NewTxManager(dbPool)

	productRepo := repository.NewProductRepository(dbPool)
	authRepo := repository.NewAuthRepository(dbPool)
	transactionRepo := repository.NewTransactionRepository()

	productService := service.NewProductService(productRepo)
	authService := service.NewAuthService(authRepo, tokenManager)
	transactionService := service.NewTransactionService(transactionRepo, txManager)

	productRoute := route.NewProductRoute(productService)
	authRoute := route.NewAuthRoute(authService)
	transactionRoute := route.NewTransactionRoute(transactionService)

	app := fiber.New()

	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")

	authRoute.RegisterRoutes(api)

	authMiddleware := middleware.Authenticate(tokenManager)

	productRoute.RegisterRoutes(api, authMiddleware)

	transactionRoute.RegisterRoutes(api, authMiddleware)

	port := config.GetEnv("PORT", "3000")
	log.Printf("Server berjalan di http://localhost:%s", port)
	log.Printf("Swagger UI: http://localhost:%s/swagger/index.html", port)
	
	log.Fatal(app.Listen(":" + port))
}

func durationEnv(key, fallback string) time.Duration {
	value := config.GetEnv(key, fallback)
	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Fatalf("Nilai %s tidak valid: %v", key, err)
	}
	return duration
}