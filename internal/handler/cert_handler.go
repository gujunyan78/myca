package handler

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"

	"myca/internal/service"
)

type CertHandler struct {
	certService *service.CertService
}

func NewCertHandler(certService *service.CertService) *CertHandler {
	return &CertHandler{certService: certService}
}

type issueRequest struct {
	Domain string `json:"domain" binding:"required"`
}

// Issue creates a new domain certificate.
func (h *CertHandler) Issue(c *gin.Context) {
	var req issueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "domain is required"})
		return
	}

	cert, err := h.certService.Issue(req.Domain)
	if err != nil {
		slog.Error("Failed to issue certificate", "domain", req.Domain, "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cert)
}

// List returns all issued certificates.
func (h *CertHandler) List(c *gin.Context) {
	certs, err := h.certService.ListAll()
	if err != nil {
		slog.Error("Failed to list certificates", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list certificates"})
		return
	}

	c.JSON(http.StatusOK, certs)
}

// DownloadCert downloads the certificate PEM file.
func (h *CertHandler) DownloadCert(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid certificate ID"})
		return
	}

	cert, err := h.certService.GetCert(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "certificate not found"})
		return
	}

	if _, err := os.Stat(cert.CertPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "certificate file not found"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename=cert.pem")
	c.Header("Content-Type", "application/x-pem-file")
	c.File(cert.CertPath)
}

// DownloadKey downloads the private key PEM file.
func (h *CertHandler) DownloadKey(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid certificate ID"})
		return
	}

	cert, err := h.certService.GetCert(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "certificate not found"})
		return
	}

	if _, err := os.Stat(cert.KeyPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "key file not found"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename=key.pem")
	c.Header("Content-Type", "application/x-pem-file")
	c.File(cert.KeyPath)
}

// DownloadFullchain downloads the fullchain PEM file.
func (h *CertHandler) DownloadFullchain(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid certificate ID"})
		return
	}

	cert, err := h.certService.GetCert(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "certificate not found"})
		return
	}

	if _, err := os.Stat(cert.FullchainPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "fullchain file not found"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename=fullchain.pem")
	c.Header("Content-Type", "application/x-pem-file")
	c.File(cert.FullchainPath)
}

func parseID(c *gin.Context) (uint, error) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint(id64), nil
}
