package repository

import (
	"database/sql"
	"encoding/json"
	"errors"

	"windshift/internal/models"
)

// RequirementTypeSettings reads the same catalog inside document transactions and in reporting.
func RequirementTypeSettings(db interface {
	QueryRow(string, ...any) *sql.Row
}, workspaceID int) (models.RequirementTypeSettings, error) {
	var settings models.RequirementTypeSettings
	var raw string
	err := db.QueryRow(`SELECT version, types_json FROM requirement_type_settings WHERE workspace_id = ?`, workspaceID).
		Scan(&settings.Version, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return models.DefaultRequirementTypes(), nil
	}
	if err != nil {
		return settings, err
	}
	err = json.Unmarshal([]byte(raw), &settings.Types)
	return settings, err
}

// SaveRequirementTypeSettings stores the catalog atomically so concurrent edits cannot remove a type
// referenced by a document or a coverage configuration.
func (r *WorkspaceRepository) SaveRequirementTypeSettings(workspaceID int, settings models.RequirementTypeSettings) (bool, error) {
	raw, err := json.Marshal(settings.Types)
	if err != nil {
		return false, err
	}
	result, err := r.db.ExecWrite(`
		INSERT INTO requirement_type_settings (workspace_id, version, types_json)
		VALUES (?, ?, ?)
		ON CONFLICT (workspace_id) DO UPDATE SET version = excluded.version, types_json = excluded.types_json
		WHERE requirement_type_settings.version = ?
	`, workspaceID, settings.Version+1, string(raw), settings.Version)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
