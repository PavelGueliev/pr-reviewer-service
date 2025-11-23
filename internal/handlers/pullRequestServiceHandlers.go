package handlers

import (
	"context"

	"pr-reviewer-service/domain"
	"pr-reviewer-service/internal/pullRequestService"
	pullApi "pr-reviewer-service/internal/web/pullRequests"
)

type PullRequestServiceHandler struct {
	svc pullRequestService.Service
}

func NewPullRequestServiceHandler(svc pullRequestService.Service) *PullRequestServiceHandler {
	return &PullRequestServiceHandler{svc: svc}
}

func prDomainErrToErrorResponse(err *domain.DomainError) pullApi.ErrorResponse {
	var resp pullApi.ErrorResponse
	resp.Error.Code = pullApi.ErrorResponseErrorCode(err.Code)
	resp.Error.Message = err.Message
	return resp
}

func buildPullResponse(pr *domain.PullRequest, reviewerIDs []string) *pullApi.PullRequest {
	return &pullApi.PullRequest{
		PullRequestId:     pr.ID,
		PullRequestName:   pr.Name,
		AuthorId:          pr.AuthorID,
		Status:            pullApi.PullRequestStatus(pr.Status),
		AssignedReviewers: reviewerIDs,
		CreatedAt:         &pr.CreatedAt,
		MergedAt:          pr.MergedAt,
	}
}

func (h *PullRequestServiceHandler) PostPullRequestCreate(
	ctx context.Context,
	req pullApi.PostPullRequestCreateRequestObject,
) (pullApi.PostPullRequestCreateResponseObject, error) {
	body := req.Body
	if body == nil {
		resp := prDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "invalid request body"),
		)
		return pullApi.PostPullRequestCreate404JSONResponse(resp), nil
	}

	if body.PullRequestId == "" || body.AuthorId == "" {
		resp := prDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "pull_request_id and author_id are required"),
		)
		return pullApi.PostPullRequestCreate404JSONResponse(resp), nil
	}

	domainPR := domain.PullRequest{
		ID:       body.PullRequestId,
		Name:     body.PullRequestName,
		AuthorID: body.AuthorId,
		Status:   domain.PRStatusOpen,
	}

	saved, reviewers, err := h.svc.CreatePRWithAutoReviewers(ctx, domainPR)
	if err != nil {
		if derr, ok := err.(*domain.DomainError); ok {
			switch derr.Code {
			case domain.ErrorCodePRExists:
				return pullApi.PostPullRequestCreate409JSONResponse(prDomainErrToErrorResponse(derr)), nil
			case domain.ErrorCodeNotFound:
				return pullApi.PostPullRequestCreate404JSONResponse(prDomainErrToErrorResponse(derr)), nil
			default:
				return nil, err
			}
		}
		return nil, err
	}

	revIDs := make([]string, 0, len(reviewers))
	for _, r := range reviewers {
		revIDs = append(revIDs, r.ID)
	}

	return pullApi.PostPullRequestCreate201JSONResponse{
		Pr: buildPullResponse(saved, revIDs),
	}, nil
}

func (h *PullRequestServiceHandler) PostPullRequestMerge(
	ctx context.Context,
	req pullApi.PostPullRequestMergeRequestObject,
) (pullApi.PostPullRequestMergeResponseObject, error) {
	body := req.Body
	if body == nil {
		resp := prDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "invalid request body"),
		)
		return pullApi.PostPullRequestMerge404JSONResponse(resp), nil
	}

	if body.PullRequestId == "" {
		resp := prDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "invalid pull_request_id"),
		)
		return pullApi.PostPullRequestMerge404JSONResponse(resp), nil
	}

	pr, reviewerIDs, err := h.svc.MergePR(ctx, body.PullRequestId)
	if err != nil {
		if derr, ok := err.(*domain.DomainError); ok && derr.Code == domain.ErrorCodeNotFound {
			return pullApi.PostPullRequestMerge404JSONResponse(prDomainErrToErrorResponse(derr)), nil
		}
		return nil, err
	}

	return pullApi.PostPullRequestMerge200JSONResponse{
		Pr: buildPullResponse(pr, reviewerIDs),
	}, nil
}

func (h *PullRequestServiceHandler) PostPullRequestReassign(
	ctx context.Context,
	req pullApi.PostPullRequestReassignRequestObject,
) (pullApi.PostPullRequestReassignResponseObject, error) {
	body := req.Body
	if body == nil {
		resp := prDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "invalid request body"),
		)
		return pullApi.PostPullRequestReassign404JSONResponse(resp), nil
	}

	if body.PullRequestId == "" || body.OldUserId == "" {
		resp := prDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "pull_request_id and old_user_id are required"),
		)
		return pullApi.PostPullRequestReassign404JSONResponse(resp), nil
	}

	pr, newReviewerID, reviewerIDs, err := h.svc.ReassignReviewer(ctx, body.PullRequestId, body.OldUserId)
	if err != nil {
		if derr, ok := err.(*domain.DomainError); ok {
			switch derr.Code {
			case domain.ErrorCodePRMerged,
				domain.ErrorCodeNotAssigned,
				domain.ErrorCodeNoCandidate:
				return pullApi.PostPullRequestReassign409JSONResponse(prDomainErrToErrorResponse(derr)), nil
			case domain.ErrorCodeNotFound:
				return pullApi.PostPullRequestReassign404JSONResponse(prDomainErrToErrorResponse(derr)), nil
			default:
				return nil, err
			}
		}
		return nil, err
	}

	respPR := buildPullResponse(pr, reviewerIDs)

	return pullApi.PostPullRequestReassign200JSONResponse{
		Pr:         *respPR,
		ReplacedBy: newReviewerID,
	}, nil
}
