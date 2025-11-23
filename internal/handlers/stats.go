package handlers

import (
	"net/http"

	"pr-reviewer-service/internal/pullRequestService"

	"github.com/labstack/echo/v4"
)

type ReviewerStatResponse struct {
	UserID      string `json:"user_id"`
	ReviewCount int64  `json:"review_count"`
}

func RegisterStatsRoutes(e *echo.Echo, prSvc pullRequestService.Service) {
	e.GET("/stats/reviewers", func(c echo.Context) error {
		ctx := c.Request().Context()

		stats, err := prSvc.GetReviewerStats(ctx)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "failed to get reviewer stats",
			})
		}

		resp := make([]ReviewerStatResponse, 0, len(stats))
		for _, s := range stats {
			resp = append(resp, ReviewerStatResponse{
				UserID:      s.UserID,
				ReviewCount: s.ReviewCount,
			})
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"items": resp,
		})
	})
}
