package handlers

import (
	"context"

	"pr-reviewer-service/domain"
	"pr-reviewer-service/internal/teamService"
	teamApi "pr-reviewer-service/internal/web/teams"
)

type TeamHandler struct {
	svc teamService.Service
}

func NewTeamHandler(svc teamService.Service) *TeamHandler {
	return &TeamHandler{svc: svc}
}

func teamDomainErrToErrorResponse(err *domain.DomainError) teamApi.ErrorResponse {
	var resp teamApi.ErrorResponse
	resp.Error.Code = teamApi.ErrorResponseErrorCode(err.Code)
	resp.Error.Message = err.Message
	return resp
}

// POST /team/add
func (h *TeamHandler) PostTeamAdd(
	ctx context.Context,
	req teamApi.PostTeamAddRequestObject,
) (teamApi.PostTeamAddResponseObject, error) {
	body := req.Body
	if body == nil {
		resp := teamDomainErrToErrorResponse(
			domain.NewDomainError(domain.ErrorCodeNotFound, "invalid request body"),
		)
		return teamApi.PostTeamAdd400JSONResponse(resp), nil
	}

	// api.TeamMember -> domain.TeamMember
	members := make([]domain.TeamMember, 0, len(body.Members))
	for _, m := range body.Members {
		if m.UserId == "" {
			resp := teamDomainErrToErrorResponse(
				domain.NewDomainError(domain.ErrorCodeNotFound, "invalid user_id"),
			)
			return teamApi.PostTeamAdd400JSONResponse(resp), nil
		}
		members = append(members, domain.TeamMember{
			ID:       m.UserId,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}

	team, err := h.svc.CreateTeamWithMembers(ctx, body.TeamName, members)
	if err != nil {
		if derr, ok := err.(*domain.DomainError); ok && derr.Code == domain.ErrorCodeTeamExists {
			return teamApi.PostTeamAdd400JSONResponse(teamDomainErrToErrorResponse(derr)), nil
		}
		return nil, err
	}

	// domain.Team -> api.Team
	respTeam := &teamApi.Team{
		TeamName: team.Name,
		Members:  make([]teamApi.TeamMember, 0, len(team.Members)),
	}
	for _, m := range team.Members {
		respTeam.Members = append(respTeam.Members, teamApi.TeamMember{
			UserId:   m.ID,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}

	return teamApi.PostTeamAdd201JSONResponse{Team: respTeam}, nil
}

// GET /team/get
func (h *TeamHandler) GetTeamGet(
	ctx context.Context,
	req teamApi.GetTeamGetRequestObject,
) (teamApi.GetTeamGetResponseObject, error) {
	team, err := h.svc.GetTeam(ctx, req.Params.TeamName)
	if err != nil {
		if derr, ok := err.(*domain.DomainError); ok && derr.Code == domain.ErrorCodeNotFound {
			return teamApi.GetTeamGet404JSONResponse(teamDomainErrToErrorResponse(derr)), nil
		}
		return nil, err
	}

	resp := teamApi.GetTeamGet200JSONResponse{
		TeamName: team.Name,
		Members:  make([]teamApi.TeamMember, 0, len(team.Members)),
	}
	for _, m := range team.Members {
		resp.Members = append(resp.Members, teamApi.TeamMember{
			UserId:   m.ID,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}

	return resp, nil
}
