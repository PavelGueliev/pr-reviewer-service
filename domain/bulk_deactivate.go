package domain

type BulkDeactivateResult struct {
	TeamName         string `json:"team_name"`
	DeactivatedUsers int    `json:"deactivated_users"`
	UpdatedPRs       int    `json:"updated_prs"`
}
