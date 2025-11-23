package userService

import (
	"context"

	"pr-reviewer-service/domain"

	"gorm.io/gorm"
)

type Repository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	SetIsActive(ctx context.Context, id string, isActive bool) (*domain.User, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).
		First(&user, "user_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *repository) SetIsActive(ctx context.Context, id string, isActive bool) (*domain.User, error) {
	if err := r.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("user_id = ?", id).
		Update("is_active", isActive).Error; err != nil {
		return nil, err
	}

	var user domain.User
	if err := r.db.WithContext(ctx).
		First(&user, "user_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
