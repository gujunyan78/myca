package model

import "time"

type Certificate struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Domain        string    `gorm:"not null" json:"domain"`
	SerialNumber  string    `gorm:"unique;not null" json:"serial_number"`
	IssuedAt      time.Time `gorm:"not null" json:"issued_at"`
	ExpiresAt     time.Time `gorm:"not null" json:"expires_at"`
	CertPath      string    `gorm:"not null" json:"cert_path"`
	KeyPath       string    `gorm:"not null" json:"key_path"`
	FullchainPath string    `gorm:"not null;default:''" json:"fullchain_path"`
	CreatedAt     time.Time `json:"created_at"`
}

func (Certificate) TableName() string {
	return "certificates"
}

type CAInfo struct {
	Exists  bool   `json:"exists"`
	Subject string `json:"subject"`
	Expires string `json:"expires"`
	Issuer  string `json:"issuer"`
}
