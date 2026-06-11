package service

import (
	"crypto/x509/pkix"
	"fmt"
	"os"
	"path/filepath"

	"myca/internal/crypto"
	"myca/internal/model"
)

type CaService struct {
	caDir string
}

func NewCaService(caDir string) *CaService {
	return &CaService{caDir: caDir}
}

// GetStatus returns the current CA status.
func (s *CaService) GetStatus() (*model.CAInfo, error) {
	if !crypto.CAExists(s.caDir) {
		return &model.CAInfo{Exists: false}, nil
	}

	cert, _, err := crypto.LoadCA(s.caDir)
	if err != nil {
		return nil, fmt.Errorf("failed to load CA: %w", err)
	}

	return &model.CAInfo{
		Exists:  true,
		Subject: cert.Subject.String(),
		Expires: cert.NotAfter.UTC().Format("2006-01-02T15:04:05Z"),
		Issuer:  cert.Issuer.String(),
	}, nil
}

// GenerateCA creates a new CA root certificate.
func (s *CaService) GenerateCA() error {
	if crypto.CAExists(s.caDir) {
		return fmt.Errorf("CA certificate already exists")
	}

	subject := &pkix.Name{
		CommonName:   "Virtual CA",
		Organization: []string{"Internal"},
		Country:      []string{"CN"},
	}

	_, _, err := crypto.GenerateCA(subject, s.caDir)
	return err
}

// GetCACertPath returns the path to the CA certificate file.
func (s *CaService) GetCACertPath() (string, error) {
	path := filepath.Join(s.caDir, "ca.crt")
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("CA certificate not found")
	}
	return path, nil
}
