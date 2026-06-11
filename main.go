package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"

	"myca/config"
	"myca/internal/handler"
	"myca/internal/repository"
	"myca/internal/service"
)

func main() {
	// Initialize structured logger
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	// Load configuration
	cfg := config.Load()

	// Ensure required directories exist
	ensureDir(cfg.CADir)
	ensureDir(cfg.CertsDir)

	// Initialize database
	db, err := repository.InitDB(cfg.DBPath)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	slog.Info("Database initialized successfully")

	// Initialize repository
	certRepo := repository.NewCertificateRepository(db)

	// Initialize services
	caSvc := service.NewCaService(cfg.CADir)
	certSvc := service.NewCertService(certRepo, cfg.CADir, cfg.CertsDir)

	// Initialize handlers
	pageH := handler.NewPageHandler()
	caH := handler.NewCAHandler(caSvc)
	certH := handler.NewCertHandler(certSvc)

	// Setup Gin router
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Load HTML templates
	r.LoadHTMLGlob("web/templates/*")

	// Static files
	r.Static("/static", "./static")

	// Routes
	r.GET("/", pageH.Index)

	api := r.Group("/api")
	{
		// CA routes
		ca := api.Group("/ca")
		{
			ca.GET("/status", caH.Status)
			ca.POST("/generate", caH.Generate)
			ca.GET("/download", caH.Download)
		}

		// Certificate routes
		certs := api.Group("/certificates")
		{
			certs.POST("", certH.Issue)
			certs.GET("", certH.List)
			certs.GET("/:id/download", certH.DownloadCert)
			certs.GET("/:id/key", certH.DownloadKey)
			certs.GET("/:id/fullchain", certH.DownloadFullchain)
		}
	}

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	slog.Info("Starting server", "address", addr)
	if err := r.Run(addr); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func ensureDir(path string) {
	if err := os.MkdirAll(path, 0755); err != nil {
		slog.Error("Failed to create directory", "path", path, "error", err)
		os.Exit(1)
	}
}
