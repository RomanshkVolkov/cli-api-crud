package repository

import (
	"context"

	"github.com/nrednav/cuid2"
	"gorm.io/gorm"
	"project-name/internal/core/domain"
)

type EntityRepository interface {
	GetEntities(ctx context.Context) ([]domain.Entities, error)
	CreateEntity(ctx context.Context, entity *domain.Entities) (*domain.Entities, error)
	UpdateEntity(ctx context.Context, id string, entity domain.Entities) (*domain.Entities, error)
	DeleteEntity(ctx context.Context, id string) error
}

type entityRepository struct {
	db *gorm.DB
}

func NewEntityRepository(db *gorm.DB) EntityRepository {
	return &entityRepository{
		db: db,
	}
}

func (r *entityRepository) GetEntities(ctx context.Context) ([]domain.Entities, error) {
	entitys := []domain.Entities{}

	err := r.db.Preload("Role").Preload("Company").Model(&domain.Entities{}).Find(&entitys).Error

	if err != nil {
		return nil, err
	}

	return entitys, nil
}

func (r *entityRepository) CreateEntity(ctx context.Context, entity *domain.Entities) (*domain.Entities, error) {
	err := r.db.Create(&entity).Error

	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (r *entityRepository) UpdateEntity(ctx context.Context, id string, entity domain.Entities) (*domain.Entities, error) {

	if err := r.db.Model(&domain.Entities{}).Where("id = ?", id).Updates(entity).Error; err != nil {
		return nil, err
	}

	return &entity, nil
}

func (r *entityRepository) DeleteEntity(ctx context.Context, id string) error {
	entity := domain.Entities{}
	err := r.db.Delete(&entity, "id = ?", id).Error
	return err
}
