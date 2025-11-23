package teamService

import (
	"context"

	"pr-reviewer-service/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	CreateTeam(ctx context.Context, name string) error
	TeamExists(ctx context.Context, name string) (bool, error)
	GetTeamWithMembers(ctx context.Context, name string) (*domain.Team, error)

	UpsertMembers(ctx context.Context, teamName string, members []domain.User) error

	SetUserActive(ctx context.Context, userID string, isActive bool) (*domain.User, error)
	GetUserByID(ctx context.Context, userID string) (*domain.User, error)

	ListActiveTeamMembersExcept(ctx context.Context, teamName string, exclude []string) ([]domain.User, error)

	ListActiveTeamMembers(ctx context.Context, teamName string) ([]domain.User, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateTeam(ctx context.Context, name string) error {
	team := domain.Team{Name: name}
	return r.db.WithContext(ctx).Create(&team).Error
}

func (r *repository) TeamExists(ctx context.Context, name string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&domain.Team{}).
		Where("team_name = ?", name).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *repository) GetTeamWithMembers(ctx context.Context, name string) (*domain.Team, error) {
	var team domain.Team
	if err := r.db.WithContext(ctx).
		Preload("Members").
		First(&team, "team_name = ?", name).Error; err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *repository) UpsertMembers(ctx context.Context, teamName string, members []domain.User) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	for _, m := range members {
		m.TeamName = teamName
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"username", "team_name", "is_active"}),
		}).Create(&m).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

func (r *repository) SetUserActive(ctx context.Context, userID string, isActive bool) (*domain.User, error) {
	if err := r.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("user_id = ?", userID).
		Update("is_active", isActive).Error; err != nil {
		return nil, err
	}

	var user domain.User
	if err := r.db.WithContext(ctx).
		First(&user, "user_id = ?", userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *repository) GetUserByID(ctx context.Context, userID string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).
		First(&user, "user_id = ?", userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *repository) ListActiveTeamMembersExcept(ctx context.Context, teamName string, exclude []string) ([]domain.User, error) {
	q := r.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("team_name = ? AND is_active = TRUE", teamName)

	if len(exclude) > 0 {
		q = q.Where("user_id NOT IN ?", exclude)
	}

	var users []domain.User
	if err := q.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *repository) ListActiveTeamMembers(ctx context.Context, teamName string) ([]domain.User, error) {
	var users []domain.User
	if err := r.db.WithContext(ctx).
		Where("team_name = ? AND is_active = TRUE", teamName).
		Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
