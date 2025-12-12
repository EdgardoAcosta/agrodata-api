package main

import (
	"log"

	"github.com/EdgardoAcosta/agrodata-api/internal/auth"
	"github.com/EdgardoAcosta/agrodata-api/internal/cache"
	"github.com/EdgardoAcosta/agrodata-api/internal/cms"
	"github.com/EdgardoAcosta/agrodata-api/internal/config"
	"github.com/EdgardoAcosta/agrodata-api/internal/database"
	"github.com/EdgardoAcosta/agrodata-api/internal/warehouse"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(database.Config{
		Driver:   cfg.DBDriver,
		Source:   cfg.DBSource,
		LogLevel: database.ParseLogLevel(cfg.LogLevel),
	})
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	// Initialize cache
	cacheInstance, err := cache.New(cache.Config{
		Driver:    cfg.CacheDriver,
		RedisAddr: cfg.RedisAddr,
		RedisPass: cfg.RedisPass,
		RedisDB:   cfg.RedisDB,
	})
	if err != nil {
		log.Fatalf("cache initialization failed: %v", err)
	}
	defer cacheInstance.Close()

	app := fiber.New(fiber.Config{
		AppName: "Agrodata API",
	})
	app.Use(recover.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	cmsHandler := cms.NewHandler(
		cms.NewService(
			cms.NewCategoryRepository(db),
			cms.NewProductRepository(db),
			cms.NewLabelRepository(db),
		),
	)

	warehouseHandler := warehouse.NewHandler(
		warehouse.NewService(
			warehouse.NewInventoryRepository(db),
			warehouse.NewCycleCountRepository(db),
		),
	)

	authService := auth.NewService(
		auth.NewRepository(db),
		cacheInstance,
		cfg.JWTSecret,
		cfg.TokenTTL,
	)
	authHandler := auth.NewHandler(authService)

	// Public routes
	authGroup := app.Group("/auth")
	authHandler.RegisterRoutes(authGroup)

	// Protected routes - require authentication
	authMiddleware := auth.Middleware(authService)

	cmsGroup := app.Group("/cms", authMiddleware)
	cmsHandler.RegisterRoutes(cmsGroup)

	warehouseGroup := app.Group("/warehouse", authMiddleware)
	warehouseHandler.RegisterRoutes(warehouseGroup)

	log.Printf("listening on :%s", cfg.AppPort)
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
