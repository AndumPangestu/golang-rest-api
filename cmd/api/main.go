package main

import (
	"log"

	"github.com/andumpangestu/golang-rest-api/internal/config"
	"github.com/andumpangestu/golang-rest-api/internal/domain"
	"github.com/andumpangestu/golang-rest-api/internal/handler"
	"github.com/andumpangestu/golang-rest-api/internal/middleware"
	"github.com/andumpangestu/golang-rest-api/internal/repository"
	"github.com/andumpangestu/golang-rest-api/internal/service"
	"github.com/andumpangestu/golang-rest-api/pkg/database"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	

	// Connect to database
	db, err := database.NewPostgresDB(cfg.GetDSN(), cfg.Server.Env == "development")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	if err := database.AutoMigrate(db, &domain.User{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService, cfg.JWT.Secret, cfg.JWT.ExpireHour)

	// Setup router
	r := setupRouter(cfg, userHandler)

	// Start server
	log.Printf("Server is running on port %s in %s mode", cfg.Server.Port, cfg.Server.Env)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func setupRouter(cfg *config.Config, userHandler *handler.UserHandler) *gin.Engine {
	// Set gin mode
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middlewares
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Public routes (Auth)
		auth := api.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		// Protected routes (Users)
		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			users.GET("/profile", userHandler.GetProfile)
			users.POST("/change-password", userHandler.ChangePassword)
			users.PUT("/:id", userHandler.Update)
			
			// Admin only routes
			users.GET("", middleware.AdminOnly(), userHandler.GetAll)
			users.GET("/:id", middleware.AdminOnly(), userHandler.GetByID)
			users.DELETE("/:id", middleware.AdminOnly(), userHandler.Delete)
		}
	}

	return r
}