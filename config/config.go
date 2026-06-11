package config

import "os"

type Config struct {
	Port     string
	CADir    string
	CertsDir string
	DBPath   string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data.db"
	}
	caDir := os.Getenv("CA_DIR")
	if caDir == "" {
		caDir = "ca"
	}
	certsDir := os.Getenv("CERTS_DIR")
	if certsDir == "" {
		certsDir = "certs"
	}
	return &Config{
		Port:     port,
		CADir:    caDir,
		CertsDir: certsDir,
		DBPath:   dbPath,
	}
}
