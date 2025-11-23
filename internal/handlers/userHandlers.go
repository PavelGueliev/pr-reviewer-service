package handlers

import (
	"context"

	"pr-reviewer-service/domain"
	"pr-reviewer-service/internal/pullRequestService"
	"pr-reviewer-service/internal/userService"
	userApi "pr-reviewer-service/internal/web/users"
)

type UserHandler struct {
	userSvc userService.Service
	prSvc   pullRequestService.Service
}

func NewUserHandler(userSvc userService.Service, prSvc pullRequestService.Service) *UserHandler {
	return &UserHandler{
		userSvc: userSvc,
		prSvc:   prSvc,
	}
}

func userDomainErrToErrorResponse(err *domain.DomainError) userApi.ErrorResponse {
	var resp userApi.ErrorResponse
	resp.Error.Code = userApi.ErrorResponseErrorCode(err.Code)
	resp.Error.Message = err.Message
	return resp
}

// POST /users/setIsActive
func (h *UserHandler) PostUsersSetIsActive(
	ctx context.Context,
	req userApi.PostUsersSetIsActiveRequestObject,
) (userApi.PostUsersSetIsActiveResponseObject, error) {
	body := req.Body
	if body == nil {
		resp := userDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "invalid request body"),
		)
		return userApi.PostUsersSetIsActive404JSONResponse(resp), nil
	}

	if body.UserId == "" {
		resp := userDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "invalid user_id"),
		)
		return userApi.PostUsersSetIsActive404JSONResponse(resp), nil
	}

	user, err := h.userSvc.SetIsActive(ctx, body.UserId, body.IsActive)
	if err != nil {
		if derr, ok := err.(*domain.DomainError); ok && derr.Code == domain.ErrorCodeNotFound {
			return userApi.PostUsersSetIsActive404JSONResponse(userDomainErrToErrorResponse(derr)), nil
		}
		return nil, err
	}

	return userApi.PostUsersSetIsActive200JSONResponse{
		User: &userApi.User{
			UserId:   user.ID,
			Username: user.Username,
			TeamName: user.TeamName,
			IsActive: user.IsActive,
		},
	}, nil
}

// GET /users/getReview
func (h *UserHandler) GetUsersGetReview(
	ctx context.Context,
	req userApi.GetUsersGetReviewRequestObject,
) (userApi.GetUsersGetReviewResponseObject, error) {
	id := req.Params.UserId
	if id == "" {
		return userApi.GetUsersGetReview200JSONResponse{
			UserId:       "",
			PullRequests: []userApi.PullRequestShort{},
		}, nil
	}

	prs, err := h.prSvc.ListPRsByReviewer(ctx, id)
	if err != nil {
		return nil, err
	}

	resp := userApi.GetUsersGetReview200JSONResponse{
		UserId:       id,
		PullRequests: make([]userApi.PullRequestShort, 0, len(prs)),
	}
	for _, p := range prs {
		resp.PullRequests = append(resp.PullRequests, userApi.PullRequestShort{
			PullRequestId:   p.ID,
			PullRequestName: p.Name,
			AuthorId:        p.AuthorID,
			Status:          userApi.PullRequestShortStatus(p.Status),
		})
	}

	return resp, nil
}
