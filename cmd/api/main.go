package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ankit-Chitrakar/todo-app/internal/config"
	"github.com/Ankit-Chitrakar/todo-app/internal/middleware"
	"github.com/Ankit-Chitrakar/todo-app/internal/repositories"
	"github.com/Ankit-Chitrakar/todo-app/internal/services"
	transport "github.com/Ankit-Chitrakar/todo-app/internal/transport/http"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// 1. Load the config
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	// 2. Database connection
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("Failed to connect DB", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("Failed to ping database", "error", err)
		os.Exit(1)
	}
	slog.Info("Database connected successfully.")

	// 3. Dependency Injection
	// Repo needs Pool -> Service needs Repo -> Handlers needs Service

	// Repositoty 
	todoRepo := repositories.NewTodoRepo(pool)
	userRepo := repositories.NewUserRepository(pool)
	refreshTokenRepo := repositories.NewRefreshTokenRepository(pool)

	// Service
	todoService := services.NewTodoService(todoRepo)
	userService := services.NewUserService(userRepo)
	passwordService := services.NewPasswordService()
	tokenService := services.NewTokenService(
		cfg.JWTAccessSecret,
		cfg.JWTRefreshSecret,
		cfg.JWTAccessTTL,
		cfg.JWTRefreshTTL,
	)
	authService := services.NewAuthService(
		userRepo,
		refreshTokenRepo,
		passwordService,
		tokenService,
	)

	// Middleware
	authMiddleware := middleware.NewAuthMiddleware(tokenService)

	// Handler
	todoHandler := transport.NewTodoHandler(todoService)
	authHandler := transport.NewAuthHandler(authService)
	userHandler := transport.NewUserHandler(userService)


	// 4. Initialize Router
	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	// 5.Define the version group 
	v1 := router.Group("/api/v1")
	{
		authHandler.RegisterRoutes(v1)
		userHandler.RegisterRoutes(v1, authMiddleware)
		todoHandler.RegisterRoutes(v1, authMiddleware)
	}
	

	// 6. Setup HTTP Server manually to allow Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a Goroutine so it doesn't block the main thread
	go func() {
		slog.Info("Server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", "error", err)
		}
	}()

	// 6. Graceful Shutdown Block
	// Create channel to listen for OS signals (Ctrl+C, Docker Stop)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	
	// Block here until signal is received
	<-quit
	slog.Info("Shutting down server...")

	// Create a deadline to finish current requests (5 seconds)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}
	slog.Info("Server exited gracefully.")
}
