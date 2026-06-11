package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"myca/internal/service"
)

type CAHandler struct {
	caService *service.CaService
}

func NewCAHandler(caService *service.CaService) *CAHandler {
	return &CAHandler{caService: caService}
}

// Status returns the current CA status.
func (h *CAHandler) Status(c *gin.Context) {
	info, err := h.caService.GetStatus()
	if err != nil {
		slog.Error("Failed to get CA status", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get CA status"})
		return
	}
	c.JSON(http.StatusOK, info)
}

// Generate creates a new CA root certificate.
func (h *CAHandler) Generate(c *gin.Context) {
	err := h.caService.GenerateCA()
	if err != nil {
		slog.Error("Failed to generate CA", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	slog.Info("CA root certificate generated successfully")
	c.JSON(http.StatusOK, gin.H{
		"message":              "CA certificate generated successfully",
		"ca_cert_download_url": "/api/ca/download",
	})
}

// Download serves the CA public certificate file.
func (h *CAHandler) Download(c *gin.Context) {
	certPath, err := h.caService.GetCACertPath()
	if err != nil {
		slog.Error("CA certificate not found", "error", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "CA certificate not found"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename=ca.crt")
	c.Header("Content-Type", "application/x-pem-file")
	c.File(certPath)
}
