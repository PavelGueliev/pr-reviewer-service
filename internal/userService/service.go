package userService

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"pr-reviewer-service/domain"
)

type Service interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	SetIsActive(ctx context.Context, id string, isActive bool) (*domain.User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewDomainError(domain.ErrorCodeNotFound, "user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *service) SetIsActive(ctx context.Context, id string, isActive bool) (*domain.User, error) {
	user, err := s.repo.SetIsActive(ctx, id, isActive)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewDomainError(domain.ErrorCodeNotFound, "user not found")
		}
		return nil, err
	}
	return user, nil
}
