package pullRequestService

import (
	"context"
	"time"

	"pr-reviewer-service/domain"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, pr *domain.PullRequest) error
	Exists(ctx context.Context, id string) (bool, error)
	GetByID(ctx context.Context, id string) (*domain.PullRequest, []string, error)

	UpdateStatusMerged(ctx context.Context, id string, mergedAt time.Time) (*domain.PullRequest, []string, error)

	SetReviewers(ctx context.Context, prID string, reviewerIDs []string) error
	ReplaceReviewer(ctx context.Context, prID, oldID, newID string) error

	ListPRsByReviewer(ctx context.Context, reviewerID string) ([]domain.PullRequestShort, error)

	GetReviewerStats(ctx context.Context) ([]domain.ReviewerStats, error)

	RemoveReviewer(ctx context.Context, prID, reviewerID string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, pr *domain.PullRequest) error {
	return r.db.WithContext(ctx).Create(pr).Error
}

func (r *repository) Exists(ctx context.Context, id string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&domain.PullRequest{}).
		Where("pull_request_id = ?", id).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *repository) GetByID(ctx context.Context, id string) (*domain.PullRequest, []string, error) {
	var pr domain.PullRequest
	if err := r.db.WithContext(ctx).
		First(&pr, "pull_request_id = ?", id).Error; err != nil {
		return nil, nil, err
	}

	var reviewers []domain.PullRequestReviewer
	if err := r.db.WithContext(ctx).
		Where("pull_request_id = ?", id).
		Find(&reviewers).Error; err != nil {
		return nil, nil, err
	}

	ids := make([]string, 0, len(reviewers))
	for _, r := range reviewers {
		ids = append(ids, r.UserID)
	}

	return &pr, ids, nil
}

func (r *repository) UpdateStatusMerged(ctx context.Context, id string, mergedAt time.Time) (*domain.PullRequest, []string, error) {
	if err := r.db.WithContext(ctx).
		Model(&domain.PullRequest{}).
		Where("pull_request_id = ?", id).
		Updates(map[string]interface{}{
			"status":    domain.PRStatusMerged,
			"merged_at": mergedAt,
		}).Error; err != nil {
		return nil, nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *repository) SetReviewers(ctx context.Context, prID string, reviewerIDs []string) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// удалить старые
	if err := tx.Where("pull_request_id = ?", prID).
		Delete(&domain.PullRequestReviewer{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// вставить новые
	for _, uid := range reviewerIDs {
		row := domain.PullRequestReviewer{
			PullRequestID: prID,
			UserID:        uid,
		}
		if err := tx.Create(&row).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

func (r *repository) ReplaceReviewer(ctx context.Context, prID, oldID, newID string) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	if err := tx.Where("pull_request_id = ? AND user_id = ?", prID, oldID).
		Delete(&domain.PullRequestReviewer{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	row := domain.PullRequestReviewer{
		PullRequestID: prID,
		UserID:        newID,
	}
	if err := tx.Create(&row).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *repository) RemoveReviewer(ctx context.Context, prID, reviewerID string) error {
	return r.db.WithContext(ctx).
		Where("pull_request_id = ? AND user_id = ?", prID, reviewerID).
		Delete(&domain.PullRequestReviewer{}).Error
}

func (r *repository) ListPRsByReviewer(ctx context.Context, reviewerID string) ([]domain.PullRequestShort, error) {
	type row struct {
		PullRequestID   string
		PullRequestName string
		AuthorID        string
		Status          string
	}

	var rows []row
	if err := r.db.WithContext(ctx).
		Table("pull_requests pr").
		Select("pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status").
		Joins("JOIN pull_request_reviewers r ON r.pull_request_id = pr.pull_request_id").
		Where("r.user_id = ?", reviewerID).
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]domain.PullRequestShort, 0, len(rows))
	for _, rr := range rows {
		result = append(result, domain.PullRequestShort{
			ID:       rr.PullRequestID,
			Name:     rr.PullRequestName,
			AuthorID: rr.AuthorID,
			Status:   domain.PRStatus(rr.Status),
		})
	}

	return result, nil
}

func (r *repository) GetReviewerStats(ctx context.Context) ([]domain.ReviewerStats, error) {
	type row struct {
		UserID string `gorm:"column:user_id"`
		Count  int64  `gorm:"column:cnt"`
	}

	var rows []row
	if err := r.db.WithContext(ctx).
		Table("pull_request_reviewers").
		Select("user_id, COUNT(*) AS cnt").
		Group("user_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	stats := make([]domain.ReviewerStats, 0, len(rows))
	for _, rr := range rows {
		stats = append(stats, domain.ReviewerStats{
			UserID:      rr.UserID,
			ReviewCount: rr.Count,
		})
	}

	return stats, nil
}
