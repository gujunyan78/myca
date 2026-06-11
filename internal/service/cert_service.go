package service

import (
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"path/filepath"
	"regexp"
	"time"

	"myca/internal/crypto"
	"myca/internal/model"
	"myca/internal/repository"
)

// domainPattern validates domain names including wildcards.
var domainPattern = regexp.MustCompile(`^(\*\.)?([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)

type CertService struct {
	repo     *repository.CertificateRepository
	caDir    string
	certsDir string
}

func NewCertService(repo *repository.CertificateRepository, caDir, certsDir string) *CertService {
	return &CertService{
		repo:     repo,
		caDir:    caDir,
		certsDir: certsDir,
	}
}

// validateDomain checks if the given domain is a valid format.
func validateDomain(domain string) error {
	if len(domain) == 0 {
		return fmt.Errorf("domain is empty")
	}
	if len(domain) > 255 {
		return fmt.Errorf("domain is too long (max 255 characters)")
	}
	if !domainPattern.MatchString(domain) {
		return fmt.Errorf("invalid domain format")
	}
	return nil
}

// Issue creates a new certificate for the given domain.
func (s *CertService) Issue(domain string) (*model.Certificate, error) {
	// Validate domain
	if err := validateDomain(domain); err != nil {
		return nil, fmt.Errorf("invalid domain: %w", err)
	}

	// Check CA exists
	if !crypto.CAExists(s.caDir) {
		return nil, fmt.Errorf("CA certificate not found, please generate CA first")
	}

	// Load CA
	caCert, caKey, err := crypto.LoadCA(s.caDir)
	if err != nil {
		return nil, fmt.Errorf("failed to load CA: %w", err)
	}

	// Generate serial number for directory naming
	serialNumber, err := generateSerialNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to generate serial number: %w", err)
	}
	serialHex := fmt.Sprintf("%X", serialNumber)

	outputDir := filepath.Join(s.certsDir, serialHex)

	// Issue the certificate
	cert, _, err := crypto.IssueCertificate(caCert, caKey, domain, outputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to issue certificate: %w", err)
	}

	// Create database record
	record := &model.Certificate{
		Domain:        domain,
		SerialNumber:  fmt.Sprintf("%X", cert.SerialNumber),
		IssuedAt:      cert.NotBefore.UTC(),
		ExpiresAt:     cert.NotAfter.UTC(),
		CertPath:      filepath.Join(outputDir, "cert.pem"),
		KeyPath:       filepath.Join(outputDir, "key.pem"),
		FullchainPath: filepath.Join(outputDir, "fullchain.pem"),
		CreatedAt:     time.Now().UTC(),
	}

	if err := s.repo.Create(record); err != nil {
		return nil, fmt.Errorf("failed to save certificate record: %w", err)
	}

	slog.Info("Certificate issued",
		"domain", domain,
		"serial", record.SerialNumber,
		"id", record.ID,
	)

	return record, nil
}

// ListAll returns all issued certificates.
func (s *CertService) ListAll() ([]model.Certificate, error) {
	return s.repo.FindAll()
}

// GetCert returns a single certificate by ID.
func (s *CertService) GetCert(id uint) (*model.Certificate, error) {
	return s.repo.FindByID(id)
}

func generateSerialNumber() (*big.Int, error) {
	serialBytes := make([]byte, 16)
	if _, err := rand.Read(serialBytes); err != nil {
		return nil, err
	}
	serial := new(big.Int).SetBytes(serialBytes)
	serial.Abs(serial)
	return serial, nil
}
