package domain

import (
	"time"
)

type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

type PullRequest struct {
	ID        string     `gorm:"type:varchar(100);primaryKey;column:pull_request_id"`
	Name      string     `gorm:"column:pull_request_name;not null"`
	AuthorID  string     `gorm:"type:varchar(100);column:author_id;not null;index"`
	Status    PRStatus   `gorm:"column:status;type:varchar(10);not null"` // OPEN | MERGED
	CreatedAt time.Time  `gorm:"column:created_at;not null;autoCreateTime"`
	MergedAt  *time.Time `gorm:"column:merged_at"`

	Reviewers []PullRequestReviewer `gorm:"foreignKey:PullRequestID;references:ID"`
}

func (PullRequest) TableName() string {
	return "pull_requests"
}

type PullRequestReviewer struct {
	PullRequestID string `gorm:"type:varchar(100);primaryKey;column:pull_request_id"`
	UserID        string `gorm:"type:varchar(100);primaryKey;column:user_id"`
}

func (PullRequestReviewer) TableName() string {
	return "pull_request_reviewers"
}

type PullRequestShort struct {
	ID       string
	Name     string
	AuthorID string
	Status   PRStatus
}
