package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/config"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/database"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/database/seeders"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
)

func main() {
	var (
		seedAll   = flag.Bool("all", false, "Seed all data")
		seedName  = flag.String("seed", "", "Seed specific data (UserSeeder, CategorySeeder, ProductSeeder)")
		clearAll  = flag.Bool("clear", false, "Clear all data from database")
		help      = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger.Init(&cfg.Logger)

	// Initialize database with migrations
	db, err := database.InitializeWithMigrations(&cfg.Database, models.GetAllModels()...)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create seeder manager
	seederManager := seeders.NewSeederManager(db.GetDB())

	// Handle commands
	switch {
	case *clearAll:
		if err := seederManager.ClearAll(); err != nil {
			log.Fatalf("Failed to clear database: %v", err)
		}
		fmt.Println("✅ Database cleared successfully")

	case *seedAll:
		if err := seederManager.SeedAll(); err != nil {
			log.Fatalf("Failed to seed database: %v", err)
		}
		fmt.Println("✅ Database seeded successfully")

	case *seedName != "":
		if err := seederManager.SeedSpecific(*seedName); err != nil {
			log.Fatalf("Failed to run seeder %s: %v", *seedName, err)
		}
		fmt.Printf("✅ Seeder %s completed successfully\n", *seedName)

	default:
		fmt.Println("❌ No command specified. Use -help for usage information.")
		showHelp()
		os.Exit(1)
	}
}

func showHelp() {
	fmt.Println("BSmart Backend Challenge - Database Seeder")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  go run cmd/seeder/main.go [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -all              Seed all data (users, categories, products)")
	fmt.Println("  -seed <name>      Seed specific data:")
	fmt.Println("                      UserSeeder     - Create test users")
	fmt.Println("                      CategorySeeder - Create product categories")
	fmt.Println("                      ProductSeeder  - Create test products")
	fmt.Println("  -clear            Clear all data from database")
	fmt.Println("  -help             Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/seeder/main.go -all")
	fmt.Println("  go run cmd/seeder/main.go -seed UserSeeder")
	fmt.Println("  go run cmd/seeder/main.go -clear")
	fmt.Println()
	fmt.Println("Environment:")
	fmt.Println("  Make sure to configure your database connection in .env file")
}