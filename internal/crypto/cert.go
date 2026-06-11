package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// IssueCertificate issues a domain certificate signed by the given CA.
func IssueCertificate(caCert *x509.Certificate, caKey *rsa.PrivateKey, domain string, outputDir string) (*x509.Certificate, *rsa.PrivateKey, error) {
	// Generate private key for the domain certificate
	privKey, err := rsa.GenerateKey(rand.Reader, rsaBits)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	// Generate serial number
	serialNumber, err := generateSerialNumber()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate serial number: %w", err)
	}

	// Generate Subject Key ID
	ski, err := GenerateSubjectKeyID(&privKey.PublicKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate subject key id: %w", err)
	}

	now := time.Now().UTC()
	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: domain,
		},
		NotBefore: now,
		NotAfter:  now.AddDate(certValidYears, 0, 0),
		KeyUsage:  x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},
		BasicConstraintsValid: true,
		IsCA:                  false,
		SubjectKeyId:          ski,
	}

	// Set SAN (Subject Alternative Name)
	template.DNSNames = []string{domain}

	// Sign the certificate with CA
	certDER, err := x509.CreateCertificate(rand.Reader, template, caCert, &privKey.PublicKey, caKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create certificate: %w", err)
	}

	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse certificate: %w", err)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Save domain certificate
	certPath := filepath.Join(outputDir, "cert.pem")
	if err := saveCertificate(certDER, certPath); err != nil {
		return nil, nil, err
	}

	// Save domain private key
	keyPath := filepath.Join(outputDir, "key.pem")
	if err := savePrivateKey(privKey, keyPath); err != nil {
		return nil, nil, err
	}

	// Save fullchain (domain cert + CA cert)
	fullchainPath := filepath.Join(outputDir, "fullchain.pem")
	if err := saveFullchain(certDER, caCert.Raw, fullchainPath); err != nil {
		return nil, nil, err
	}

	return cert, privKey, nil
}

func saveFullchain(certDER, caDER []byte, path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to create fullchain file: %w", err)
	}
	defer file.Close()

	// Write domain cert
	if err := pem.Encode(file, &pem.Block{Type: "CERTIFICATE", Bytes: certDER}); err != nil {
		return err
	}
	// Write CA cert
	if err := pem.Encode(file, &pem.Block{Type: "CERTIFICATE", Bytes: caDER}); err != nil {
		return err
	}
	return nil
}
