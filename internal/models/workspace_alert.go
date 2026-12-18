package models

import "time"

// Workspace alert scopes.
const (
	WorkspaceAlertScopeAll        = "all"
	WorkspaceAlertScopeUnassigned = "unassigned"
)

// WorkspaceAlertRule notifies the members of a team bound to the workspace
// about events of one type. The unassigned scope only fires for items without
// an assignee.
type WorkspaceAlertRule struct {
	ID          int       `json:"id"`
	WorkspaceID int       `json:"workspace_id"`
	TeamID      int       `json:"team_id"`
	EventType   string    `json:"event_type"`
	Scope       string    `json:"scope"`
	CreatedBy   *int      `json:"created_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	TeamName    string    `json:"team_name,omitempty"`
}
