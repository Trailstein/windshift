package repository

import (
	"context"
	"database/sql"
	"fmt"

	"windshift/internal/database"
	"windshift/internal/models"
)

// WorkspaceAlertRepository owns workspace_alert_rules.
type WorkspaceAlertRepository struct {
	db database.Database
}

// NewWorkspaceAlertRepository constructs the repository.
func NewWorkspaceAlertRepository(db database.Database) *WorkspaceAlertRepository {
	return &WorkspaceAlertRepository{db: db}
}

const workspaceAlertRuleSelect = `SELECT r.id, r.workspace_id, r.team_id, r.event_type, r.scope, r.created_by, r.created_at, r.updated_at, t.name
	FROM workspace_alert_rules r
	JOIN teams t ON t.id = r.team_id`

// List returns every alert rule of a workspace.
func (r *WorkspaceAlertRepository) List(ctx context.Context, workspaceID int) ([]models.WorkspaceAlertRule, error) {
	return r.query(ctx, workspaceAlertRuleSelect+` WHERE r.workspace_id = ? ORDER BY r.id`, workspaceID)
}

// ListBoundForEvent returns the rules for an event whose team is still bound
// to the workspace.
func (r *WorkspaceAlertRepository) ListBoundForEvent(ctx context.Context, workspaceID int, eventType string) ([]models.WorkspaceAlertRule, error) {
	return r.query(ctx, workspaceAlertRuleSelect+`
		JOIN team_workspace_bindings b ON b.team_id = r.team_id AND b.workspace_id = r.workspace_id
		WHERE r.workspace_id = ? AND r.event_type = ? ORDER BY r.id`, workspaceID, eventType)
}

// Get returns one alert rule scoped to its workspace.
func (r *WorkspaceAlertRepository) Get(ctx context.Context, workspaceID, ruleID int) (*models.WorkspaceAlertRule, error) {
	rules, err := r.query(ctx, workspaceAlertRuleSelect+` WHERE r.id = ? AND r.workspace_id = ?`, ruleID, workspaceID)
	if err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, ErrNotFound
	}
	return &rules[0], nil
}

// Create inserts an alert rule and returns its id.
func (r *WorkspaceAlertRepository) Create(ctx context.Context, rule *models.WorkspaceAlertRule) (int, error) {
	var id int
	err := r.db.QueryRowWriteContext(ctx, `INSERT INTO workspace_alert_rules (workspace_id, team_id, event_type, scope, created_by)
		VALUES (?, ?, ?, ?, ?) RETURNING id`,
		rule.WorkspaceID, rule.TeamID, rule.EventType, rule.Scope, nullableInt(rule.CreatedBy)).Scan(&id)
	if database.IsUniqueConstraintError(err) {
		return 0, ErrDuplicateEntry
	}
	if err != nil {
		return 0, fmt.Errorf("create workspace alert rule: %w", err)
	}
	return id, nil
}

// Update replaces the team, event type and scope of an alert rule.
func (r *WorkspaceAlertRepository) Update(ctx context.Context, rule *models.WorkspaceAlertRule) error {
	result, err := r.db.ExecWriteContext(ctx, `UPDATE workspace_alert_rules
		SET team_id = ?, event_type = ?, scope = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND workspace_id = ?`,
		rule.TeamID, rule.EventType, rule.Scope, rule.ID, rule.WorkspaceID)
	if database.IsUniqueConstraintError(err) {
		return ErrDuplicateEntry
	}
	if err != nil {
		return fmt.Errorf("update workspace alert rule: %w", err)
	}
	return requireAffected(result)
}

// Delete removes an alert rule scoped to its workspace.
func (r *WorkspaceAlertRepository) Delete(ctx context.Context, workspaceID, ruleID int) error {
	result, err := r.db.ExecWriteContext(ctx, `DELETE FROM workspace_alert_rules WHERE id = ? AND workspace_id = ?`, ruleID, workspaceID)
	if err != nil {
		return fmt.Errorf("delete workspace alert rule: %w", err)
	}
	return requireAffected(result)
}

func (r *WorkspaceAlertRepository) query(ctx context.Context, query string, args ...any) ([]models.WorkspaceAlertRule, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace alert rules: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var rules []models.WorkspaceAlertRule
	for rows.Next() {
		var rule models.WorkspaceAlertRule
		var createdBy sql.NullInt64
		if err := rows.Scan(&rule.ID, &rule.WorkspaceID, &rule.TeamID, &rule.EventType, &rule.Scope, &createdBy,
			&rule.CreatedAt, &rule.UpdatedAt, &rule.TeamName); err != nil {
			return nil, fmt.Errorf("scan workspace alert rule: %w", err)
		}
		if createdBy.Valid {
			value := int(createdBy.Int64)
			rule.CreatedBy = &value
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}
