package pullRequestService

import (
	"context"
	"errors"
	"math/rand"
	"time"

	"gorm.io/gorm"

	"pr-reviewer-service/domain"
	"pr-reviewer-service/internal/teamService"
)

type Service interface {
	CreatePRWithAutoReviewers(ctx context.Context, pr domain.PullRequest) (*domain.PullRequest, []domain.User, error)
	MergePR(ctx context.Context, prID string) (*domain.PullRequest, []string, error)
	ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*domain.PullRequest, string, []string, error)
	ListPRsByReviewer(ctx context.Context, reviewerID string) ([]domain.PullRequestShort, error)

	GetReviewerStats(ctx context.Context) ([]domain.ReviewerStats, error)

	BulkDeactivateTeam(ctx context.Context, teamName string) (domain.BulkDeactivateResult, error)
}

type service struct {
	repo     Repository
	teamRepo teamService.Repository
	rnd      *rand.Rand
}

func NewService(repo Repository, teamRepo teamService.Repository) Service {
	src := rand.NewSource(time.Now().UnixNano())
	return &service{
		repo:     repo,
		teamRepo: teamRepo,
		rnd:      rand.New(src),
	}
}

func (s *service) GetReviewerStats(ctx context.Context) ([]domain.ReviewerStats, error) {
	return s.repo.GetReviewerStats(ctx)
}

func (s *service) CreatePRWithAutoReviewers(
	ctx context.Context,
	pr domain.PullRequest,
) (*domain.PullRequest, []domain.User, error) {
	exists, err := s.repo.Exists(ctx, pr.ID)
	if err != nil {
		return nil, nil, err
	}
	if exists {
		return nil, nil, domain.NewDomainError(domain.ErrorCodePRExists, "PR id already exists")
	}

	author, err := s.teamRepo.GetUserByID(ctx, pr.AuthorID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, domain.NewDomainError(domain.ErrorCodeNotFound, "author not found")
		}
		return nil, nil, err
	}

	exclude := []string{author.ID}
	candidates, err := s.teamRepo.ListActiveTeamMembersExcept(ctx, author.TeamName, exclude)
	if err != nil {
		return nil, nil, err
	}

	reviewers := s.chooseRandomReviewers(candidates, 2)

	pr.Status = domain.PRStatusOpen
	if err := s.repo.Create(ctx, &pr); err != nil {
		return nil, nil, err
	}

	reviewerIDs := make([]string, 0, len(reviewers))
	for _, r := range reviewers {
		reviewerIDs = append(reviewerIDs, r.ID)
	}

	if err := s.repo.SetReviewers(ctx, pr.ID, reviewerIDs); err != nil {
		return nil, nil, err
	}

	saved, _, err := s.repo.GetByID(ctx, pr.ID)
	if err != nil {
		return nil, nil, err
	}

	return saved, reviewers, nil
}

func (s *service) MergePR(
	ctx context.Context,
	prID string,
) (*domain.PullRequest, []string, error) {
	pr, reviewerIDs, err := s.repo.GetByID(ctx, prID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, domain.NewDomainError(domain.ErrorCodeNotFound, "PR not found")
		}
		return nil, nil, err
	}

	if pr.Status == domain.PRStatusMerged {
		return pr, reviewerIDs, nil
	}

	now := time.Now().UTC()
	mergedPr, mergedReviewers, err := s.repo.UpdateStatusMerged(ctx, prID, now)
	if err != nil {
		return nil, nil, err
	}

	return mergedPr, mergedReviewers, nil
}

func (s *service) ReassignReviewer(
	ctx context.Context,
	prID, oldReviewerID string,
) (*domain.PullRequest, string, []string, error) {
	pr, reviewerIDs, err := s.repo.GetByID(ctx, prID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", nil, domain.NewDomainError(domain.ErrorCodeNotFound, "PR not found")
		}
		return nil, "", nil, err
	}

	if pr.Status == domain.PRStatusMerged {
		return nil, "", nil, domain.NewDomainError(domain.ErrorCodePRMerged, "cannot reassign on merged PR")
	}

	oldReviewer, err := s.teamRepo.GetUserByID(ctx, oldReviewerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", nil, domain.NewDomainError(domain.ErrorCodeNotFound, "reviewer not found")
		}
		return nil, "", nil, err
	}

	if !containsString(reviewerIDs, oldReviewerID) {
		return nil, "", nil, domain.NewDomainError(domain.ErrorCodeNotAssigned, "reviewer is not assigned to this PR")
	}

	exclude := make([]string, 0, len(reviewerIDs)+1)
	exclude = append(exclude, oldReviewerID)
	exclude = append(exclude, reviewerIDs...)

	candidates, err := s.teamRepo.ListActiveTeamMembersExcept(ctx, oldReviewer.TeamName, exclude)
	if err != nil {
		return nil, "", nil, err
	}
	if len(candidates) == 0 {
		return nil, "", nil, domain.NewDomainError(domain.ErrorCodeNoCandidate, "no active replacement candidate in team")
	}

	newReviewer := s.chooseRandomReviewers(candidates, 1)[0]

	if err := s.repo.ReplaceReviewer(ctx, prID, oldReviewerID, newReviewer.ID); err != nil {
		return nil, "", nil, err
	}

	updatedPr, updatedReviewerIDs, err := s.repo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", nil, err
	}

	return updatedPr, newReviewer.ID, updatedReviewerIDs, nil
}

func (s *service) ListPRsByReviewer(ctx context.Context, reviewerID string) ([]domain.PullRequestShort, error) {
	return s.repo.ListPRsByReviewer(ctx, reviewerID)
}

func (s *service) BulkDeactivateTeam(ctx context.Context, teamName string) (domain.BulkDeactivateResult, error) {
	res := domain.BulkDeactivateResult{
		TeamName: teamName,
	}

	users, err := s.teamRepo.ListActiveTeamMembers(ctx, teamName)
	if err != nil {
		return res, err
	}
	if len(users) == 0 {
		return res, nil
	}

	for _, u := range users {
		if _, err := s.teamRepo.SetUserActive(ctx, u.ID, false); err != nil {
			return res, err
		}
		res.DeactivatedUsers++

		// все PR, где он был ревьювером
		prs, err := s.repo.ListPRsByReviewer(ctx, u.ID)
		if err != nil {
			return res, err
		}

		for _, prShort := range prs {
			// по условию: менять ревьюверов после MERGED нельзя
			if prShort.Status == domain.PRStatusMerged {
				continue
			}

			pr, reviewerIDs, err := s.repo.GetByID(ctx, prShort.ID)
			if err != nil {
				return res, err
			}

			exclude := make([]string, 0, len(reviewerIDs)+2)
			exclude = append(exclude, u.ID, pr.AuthorID)
			exclude = append(exclude, reviewerIDs...)

			candidates, err := s.teamRepo.ListActiveTeamMembersExcept(ctx, u.TeamName, exclude)
			if err != nil {
				return res, err
			}

			if len(candidates) == 0 {

				if err := s.repo.RemoveReviewer(ctx, pr.ID, u.ID); err != nil {
					return res, err
				}
			} else {
				newReviewer := s.chooseRandomReviewers(candidates, 1)[0]
				if err := s.repo.ReplaceReviewer(ctx, pr.ID, u.ID, newReviewer.ID); err != nil {
					return res, err
				}
			}

			res.UpdatedPRs++
		}
	}

	return res, nil
}

func containsString(list []string, target string) bool {
	for _, id := range list {
		if id == target {
			return true
		}
	}
	return false
}

func (s *service) chooseRandomReviewers(users []domain.User, n int) []domain.User {
	if len(users) == 0 || n <= 0 {
		return []domain.User{}
	}
	if len(users) <= n {
		return users
	}

	idxs := s.rnd.Perm(len(users))[:n]
	res := make([]domain.User, 0, n)
	for _, i := range idxs {
		res = append(res, users[i])
	}
	return res
}
