package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"music-support/internal/handler"
	"music-support/internal/cache"
	"music-support/internal/provider"
	"music-support/internal/provider/firecrawl"
	"music-support/internal/provider/websearch"
	"music-support/internal/service"
)

func main() {
	// Load .env file (ignore error if not present, e.g. in Docker)
	_ = godotenv.Load()

	// Initialize cache
	c := cache.New(30) // 30 minute TTL

	// Initialize provider registry
	registry := provider.NewRegistry()

	// Register Firecrawl provider (full scrape — rich content)
	fcAPIKey := os.Getenv("FIRECRAWL_API_KEY")
	if fcAPIKey != "" {
		fcProvider := firecrawl.NewProvider(fcAPIKey)
		registry.Register(fcProvider)
		log.Printf("Registered provider: %s", fcProvider.Name())

		// Register WebSearch provider (search-only — lightweight fallback)
		wsProvider := websearch.NewProvider(fcAPIKey)
		registry.Register(wsProvider)
		log.Printf("Registered provider: %s", wsProvider.Name())
	} else {
		log.Println("WARNING: FIRECRAWL_API_KEY not set, Firecrawl and WebSearch providers disabled")
	}

	// Initialize service
	svc := service.New(registry, c)

	// Initialize handler
	h := handler.New(svc)

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(handler.CORSMiddleware())

	// Routes
	api := r.Group("/api/v1")
	{
		api.GET("/search", h.Search)
		api.GET("/health", h.Health)
	}

	// Get port from env or default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Music Support server starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
