package main

import (
	"context"
	"log"
	nethttp "net/http"
	"os"

	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"task-management/internal/adapters/inbound/http"
	postgres "task-management/internal/adapters/outbound/postgres"
	"task-management/internal/adapters/outbound/postgres/db"
	"task-management/internal/application"
)

func main() {

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found; using system environment")
	}

	// Connect to PostgreSQL
	pool, err := db.NewPostgresConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	log.Println("PostgreSQL connected successfully")

	// Dependency Injection
	taskRepository := postgres.NewTaskRepository(pool)

	taskService := application.NewTaskService(taskRepository)

	taskHandler := http.NewTaskHandler(taskService)

	// Initialize Echo
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Register routes
	http.RegisterTaskRoutes(e, taskHandler)

	// Start server with graceful shutdown
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	go func() {
		if err := e.Start(":" + port); err != nil {
			if err == nethttp.ErrServerClosed {
				log.Println("HTTP server stopped successfully")
				return
			}

			log.Printf("Server error: %v", err)
			os.Exit(1)
		}
	}()
	log.Println("Server started on port " + port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Server shut down successfully")
}
