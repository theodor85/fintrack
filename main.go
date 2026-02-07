package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"fintrack/internal/database"
	"fintrack/internal/repository/sqlite"
	"fintrack/internal/service"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Initialize database
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Failed to get home directory:", err)
	}

	dbPath := filepath.Join(homeDir, ".fintrack", "fintrack.db")
	db, err := database.InitDB(dbPath)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Apply migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to apply migrations:", err)
	}

	// Create repositories
	accountRepo := sqlite.NewAccountRepository(db)
	currencyRepo := sqlite.NewCurrencyRepository(db)

	// Create services
	accountService := service.NewAccountService(accountRepo, currencyRepo)

	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err = wails.Run(&options.App{
		Title:  "fintrack",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
			accountService,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
