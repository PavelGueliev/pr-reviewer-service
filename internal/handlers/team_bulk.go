package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"pr-reviewer-service/internal/pullRequestService"
)

type bulkDeactivateRequest struct {
	TeamName string `json:"team_name"`
}

type bulkDeactivateResponse struct {
	TeamName         string `json:"team_name"`
	DeactivatedUsers int    `json:"deactivated_users"`
	UpdatedPRs       int    `json:"updated_prs"`
}

func RegisterTeamBulkRoutes(e *echo.Echo, prSvc pullRequestService.Service) {
	e.POST("/teams/deactivate", func(c echo.Context) error {
		var req bulkDeactivateRequest
		if err := c.Bind(&req); err != nil || req.TeamName == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "invalid request body",
			})
		}

		ctx := c.Request().Context()
		result, err := prSvc.BulkDeactivateTeam(ctx, req.TeamName)
		if err != nil {
			// для простоты — 500 с текстом ошибки
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
		}

		resp := bulkDeactivateResponse{
			TeamName:         result.TeamName,
			DeactivatedUsers: result.DeactivatedUsers,
			UpdatedPRs:       result.UpdatedPRs,
		}
		return c.JSON(http.StatusOK, resp)
	})
}
