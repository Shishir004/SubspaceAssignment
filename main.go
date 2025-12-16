package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/database"
	"linkedin-automation/internal/logger"
	"linkedin-automation/pkg/automation"
)

func main() {
	// Initialize logger
	logger := logger.NewLogger("INFO")
	logger.Info("Starting LinkedIn Automation Tool")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatal("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.Initialize(cfg.Database.Path)
	if err != nil {
		logger.Fatal("Failed to initialize database: %v", err)
	}
	defer db.Close()

	logger.Info("Database initialized successfully")

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Info("Received shutdown signal, cleaning up...")
		cancel()
	}()

	// Initialize automation engine
	engine, err := automation.NewEngine(cfg, logger, db)
	if err != nil {
		logger.Fatal("Failed to create automation engine: %v", err)
	}

	// Run automation
	if err := engine.Run(ctx); err != nil {
		logger.Error("Automation failed: %v", err)
		log.Fatal(err)
	}

	logger.Info("Automation completed successfully")
}

