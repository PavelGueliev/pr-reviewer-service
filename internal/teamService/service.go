package teamService

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"pr-reviewer-service/domain"
)

type Service interface {
	CreateTeamWithMembers(ctx context.Context, teamName string, members []domain.TeamMember) (*domain.Team, error)
	GetTeam(ctx context.Context, teamName string) (*domain.Team, error)

	SetUserActive(ctx context.Context, userID string, isActive bool) (*domain.User, error)
	GetUserByID(ctx context.Context, userID string) (*domain.User, error)

	ListActiveTeamMembersExcept(ctx context.Context, teamName string, exclude []string) ([]domain.User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateTeamWithMembers(ctx context.Context, teamName string, members []domain.TeamMember) (*domain.Team, error) {
	exists, err := s.repo.TeamExists(ctx, teamName)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.NewDomainError(domain.ErrorCodeTeamExists, "team_name already exists")
	}

	// TeamMember -> User
	users := make([]domain.User, 0, len(members))
	for _, m := range members {
		users = append(users, domain.User{
			ID:       m.ID,
			Username: m.Username,
			TeamName: teamName,
			IsActive: m.IsActive,
		})
	}

	if err := s.repo.CreateTeam(ctx, teamName); err != nil {
		return nil, err
	}
	if err := s.repo.UpsertMembers(ctx, teamName, users); err != nil {
		return nil, err
	}

	team, err := s.repo.GetTeamWithMembers(ctx, teamName)
	if err != nil {
		return nil, err
	}
	return team, nil
}

func (s *service) GetTeam(ctx context.Context, teamName string) (*domain.Team, error) {
	team, err := s.repo.GetTeamWithMembers(ctx, teamName)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewDomainError(domain.ErrorCodeNotFound, "team not found")
		}
		return nil, err
	}
	return team, nil
}

func (s *service) SetUserActive(ctx context.Context, userID string, isActive bool) (*domain.User, error) {
	user, err := s.repo.SetUserActive(ctx, userID, isActive)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewDomainError(domain.ErrorCodeNotFound, "user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *service) GetUserByID(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewDomainError(domain.ErrorCodeNotFound, "user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *service) ListActiveTeamMembersExcept(ctx context.Context, teamName string, exclude []string) ([]domain.User, error) {
	return s.repo.ListActiveTeamMembersExcept(ctx, teamName, exclude)
}
