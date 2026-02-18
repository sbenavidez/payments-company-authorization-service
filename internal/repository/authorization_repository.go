package repository

import (
	"github.com/payments-company/authorization-service/internal/models"
	"gorm.io/gorm"
)

type AuthorizationRepository interface {
	Create(auth *models.Authorization) error
	Update(auth *models.Authorization) error
	FindByID(id string) (*models.Authorization, error)
	FindByTransactionID(transactionID string) (*models.Authorization, error)
	FindAll(limit, offset int) ([]models.Authorization, error)
	Count() (int64, error)
}

type authorizationRepository struct {
	db *gorm.DB
}

func NewAuthorizationRepository(db *gorm.DB) AuthorizationRepository {
	return &authorizationRepository{db: db}
}

func (r *authorizationRepository) Create(auth *models.Authorization) error {
	return r.db.Create(auth).Error
}

func (r *authorizationRepository) Update(auth *models.Authorization) error {
	return r.db.Save(auth).Error
}

func (r *authorizationRepository) FindByID(id string) (*models.Authorization, error) {
	var auth models.Authorization
	err := r.db.Where("id = ?", id).First(&auth).Error
	if err != nil {
		return nil, err
	}
	return &auth, nil
}

func (r *authorizationRepository) FindByTransactionID(transactionID string) (*models.Authorization, error) {
	var auth models.Authorization
	err := r.db.Where("transaction_id = ?", transactionID).First(&auth).Error
	if err != nil {
		return nil, err
	}
	return &auth, nil
}

func (r *authorizationRepository) FindAll(limit, offset int) ([]models.Authorization, error) {
	var authorizations []models.Authorization
	err := r.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&authorizations).Error
	return authorizations, err
}

func (r *authorizationRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.Authorization{}).Count(&count).Error
	return count, err
}
