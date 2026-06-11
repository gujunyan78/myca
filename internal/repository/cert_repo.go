package repository

import (
	"gorm.io/gorm"

	"myca/internal/model"
)

type CertificateRepository struct {
	db *gorm.DB
}

func NewCertificateRepository(db *gorm.DB) *CertificateRepository {
	return &CertificateRepository{db: db}
}

// Create inserts a new certificate record.
func (r *CertificateRepository) Create(cert *model.Certificate) error {
	return r.db.Create(cert).Error
}

// FindAll returns all certificate records ordered by id descending.
func (r *CertificateRepository) FindAll() ([]model.Certificate, error) {
	var certs []model.Certificate
	err := r.db.Order("id DESC").Find(&certs).Error
	return certs, err
}

// FindByID returns a certificate record by its ID.
func (r *CertificateRepository) FindByID(id uint) (*model.Certificate, error) {
	var cert model.Certificate
	err := r.db.First(&cert, id).Error
	if err != nil {
		return nil, err
	}
	return &cert, nil
}
