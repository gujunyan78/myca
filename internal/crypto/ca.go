package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

const (
	rsaBits        = 2048
	certValidYears = 10
)

// GenerateCA creates a self-signed CA root certificate and saves to keyDir.
func GenerateCA(subject *pkix.Name, keyDir string) (*x509.Certificate, *rsa.PrivateKey, error) {
	if subject == nil {
		subject = &pkix.Name{
			CommonName:   "Virtual CA",
			Organization: []string{"Internal"},
			Country:      []string{"CN"},
		}
	}

	// Generate RSA private key
	privKey, err := rsa.GenerateKey(rand.Reader, rsaBits)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate CA private key: %w", err)
	}

	// Generate serial number
	serialNumber, err := generateSerialNumber()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate serial number: %w", err)
	}

	now := time.Now().UTC()
	template := &x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               *subject,
		NotBefore:             now,
		NotAfter:              now.AddDate(certValidYears, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{},
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            0,
		MaxPathLenZero:        true,
	}

	// Self-sign the CA certificate
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &privKey.PublicKey, privKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create CA certificate: %w", err)
	}

	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse CA certificate: %w", err)
	}

	// Ensure directory exists
	if err := os.MkdirAll(keyDir, 0700); err != nil {
		return nil, nil, fmt.Errorf("failed to create CA directory: %w", err)
	}

	// Save private key
	keyPath := filepath.Join(keyDir, "ca.key")
	if err := savePrivateKey(privKey, keyPath); err != nil {
		return nil, nil, err
	}

	// Save certificate
	certPath := filepath.Join(keyDir, "ca.crt")
	if err := saveCertificate(certDER, certPath); err != nil {
		return nil, nil, err
	}

	return cert, privKey, nil
}

// LoadCA loads the CA certificate and private key from the given directory.
func LoadCA(keyDir string) (*x509.Certificate, *rsa.PrivateKey, error) {
	certPath := filepath.Join(keyDir, "ca.crt")
	keyPath := filepath.Join(keyDir, "ca.key")

	cert, err := loadCertificate(certPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load CA certificate: %w", err)
	}

	privKey, err := loadPrivateKey(keyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load CA private key: %w", err)
	}

	return cert, privKey, nil
}

// CAExists checks if CA files exist in the given directory.
func CAExists(keyDir string) bool {
	certPath := filepath.Join(keyDir, "ca.crt")
	keyPath := filepath.Join(keyDir, "ca.key")
	_, err1 := os.Stat(certPath)
	_, err2 := os.Stat(keyPath)
	return err1 == nil && err2 == nil
}

// generateSerialNumber generates a random 128-bit serial number.
func generateSerialNumber() (*big.Int, error) {
	serialBytes := make([]byte, 16)
	if _, err := rand.Read(serialBytes); err != nil {
		return nil, err
	}
	serial := new(big.Int).SetBytes(serialBytes)
	serial.Abs(serial)
	return serial, nil
}

// GenerateSubjectKeyID generates a 20-byte SHA-1 hash of the public key bytes.
func GenerateSubjectKeyID(pub interface{}) ([]byte, error) {
	pubBytes, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, err
	}
	hash := sha1.Sum(pubBytes)
	return hash[:], nil
}

func savePrivateKey(key *rsa.PrivateKey, path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to create key file: %w", err)
	}
	defer file.Close()

	return pem.Encode(file, &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
}

func saveCertificate(der []byte, path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to create cert file: %w", err)
	}
	defer file.Close()

	return pem.Encode(file, &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: der,
	})
}

func loadCertificate(path string) (*x509.Certificate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}
	return x509.ParseCertificate(block.Bytes)
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8
		k, err2 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err2 != nil {
			return nil, fmt.Errorf("failed to parse private key: %w (also tried PKCS8: %w)", err, err2)
		}
		rsaKey, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("private key is not RSA")
		}
		return rsaKey, nil
	}
	return key, nil
}
