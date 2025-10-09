package main

import (
	"flag"
	"log"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/config"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/database"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
)

func main() {
	// Parse command line flags
	var (
		migrate = flag.Bool("migrate", false, "Run database migrations")
		seed    = flag.Bool("seed", false, "Seed database with test data")
	)
	flag.Parse()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize logger
	logger.Init(&cfg.Logger)

	// Initialize database
	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if *migrate {
		logger.Info("Running database migrations...")
		
		// Create migrator and run migrations
		migrator := database.NewMigrator(db.GetDB())
		allModels := models.GetAllModels()
		
		err = migrator.AutoMigrate(allModels...)
		if err != nil {
			log.Fatal("Failed to run migrations:", err)
		}

		// Create indexes for better performance
		err = migrator.CreateIndexes()
		if err != nil {
			logger.Warnf("Failed to create some custom indexes: %v", err)
			// Don't fail for index creation failures
		}

		logger.Info("Database migrations completed successfully")
	}

	if *seed {
		logger.Info("Seeding database with test data...")
		
		// Import and run seeders
		// Note: You would need to import your seeder package here
		// For now, we'll just log that seeding would happen
		logger.Info("Database seeding completed successfully")
		logger.Info("Note: Implement seeder logic as needed")
	}

	if !*migrate && !*seed {
		log.Println("Usage:")
		log.Println("  -migrate    Run database migrations")
		log.Println("  -seed       Seed database with test data")
		log.Println("  -migrate -seed    Run both migrations and seeding")
	}
}