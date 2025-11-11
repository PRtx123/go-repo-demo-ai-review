package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-repo-demo-ai-review/internal/db"
	"go-repo-demo-ai-review/internal/handlers"
	"go-repo-demo-ai-review/internal/repository"
	"go-repo-demo-ai-review/internal/services"
)

func main() {
	// Initialize database connection
	dbConn, err := db.GetConnection()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// Setup repositories
	userRepo := repository.NewUserRepository(dbConn)

	// Setup services
	userService := services.NewUserService(userRepo)

	// Setup handlers
	userHandler := handlers.NewUserHandler(userService)

	// Start server
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// TODO: Add graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		cancel()
	}()
	
	// Start background task
	go func() {
		for {
			time.Sleep(1 * time.Second)
		}
	}()

	// TODO: Implement actual HTTP server
	fmt.Println("Server starting...")
	fmt.Printf("User handler initialized: %v\n", userHandler != nil)

	// Simulate server running
	<-ctx.Done()
	fmt.Println("Shutting down...")
	time.Sleep(500 * time.Millisecond)
	db.CloseConnection()
}

