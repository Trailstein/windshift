package services

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
	"uuid"

	"windshift/internal/database"
	"windshift/internal/logger"
	"windshift/internal/models"
	"windshift/internal/repository"
)

var ErrRequirementTypesConflict = errors.New("requirement types have changed; reload before saving")

func validateRequirementType(tx database.Tx, workspaceID int, id string) error {
	settings, err := repository.RequirementTypeSettings(tx, workspaceID)
	if err != nil {
		return err
	}
	if !settings.Contains(id, false) {
		return ErrRequirementTypeInvalid
	}
	return nil
}

func (s *RequirementApplicationService) TypeSettings(userID, workspaceID int) (models.RequirementTypeSettings, error) {
	if err := requireRequirementsEnabled(s.requirements.db, workspaceID); err != nil {
		return models.RequirementTypeSettings{}, err
	}
	for _, perm := range []string{models.PermissionPageView, models.PermissionTestView, models.PermissionWorkspaceAdmin,
		models.PermissionPageAdmin, models.PermissionPageCreate, models.PermissionPageEdit} {
		ok, err := s.pageAuth.HasWorkspacePermissionFor(userID, workspaceID, perm)
		if err != nil {
			return models.RequirementTypeSettings{}, err
		}
		if ok {
			return repository.RequirementTypeSettings(s.requirements.db, workspaceID)
		}
	}
	return models.RequirementTypeSettings{}, ErrRequirementNotFound
}

// IDs are permanent: a rename or template edit never rewrites documents.
// New entries arrive without an ID; retire existing entries by disabling them.
func prepareRequirementTypes(current, next models.RequirementTypeSettings) error {
	if current.Version != next.Version {
		return ErrRequirementTypesConflict
	}
	if len(next.Types) > 100 {
		return ErrRequirementTypeInvalid
	}
	remaining := make(map[string]bool, len(current.Types))
	for _, typ := range current.Types {
		remaining[typ.ID] = true
	}
	names := make(map[string]bool)
	defaults := 0
	for i := range next.Types {
		typ := &next.Types[i]
		switch {
		case typ.ID == "":
			typ.ID = "custom_" + uuid.New().String()
		case remaining[typ.ID]:
			delete(remaining, typ.ID)
		default:
			return ErrRequirementTypeInvalid
		}
		typ.Name = strings.TrimSpace(typ.Name)
		name := strings.ToLower(typ.Name)
		if name == "" {
			if !slices.Contains(models.RequirementTypes, typ.ID) {
				return ErrRequirementTypeInvalid
			}
			name = strings.ReplaceAll(typ.ID, "_", " ")
		}
		if names[name] || utf8.RuneCountInString(typ.Name) > 80 || (typ.Template != nil && len(*typ.Template) > 65536) {
			return ErrRequirementTypeInvalid
		}
		names[name] = true
		if typ.Default {
			if !typ.Enabled {
				return ErrRequirementTypeInvalid
			}
			defaults++
		}
	}
	if defaults != 1 || len(remaining) != 0 {
		return ErrRequirementTypeInvalid
	}
	return nil
}

func (s *RequirementApplicationService) SetTypeSettings(actor AuditActor, workspaceID int, next models.RequirementTypeSettings) (models.RequirementTypeSettings, error) {
	var empty models.RequirementTypeSettings
	keys, err := s.KeySettings(actor.UserID, workspaceID)
	if err != nil {
		return empty, err
	}
	current, err := repository.RequirementTypeSettings(s.requirements.db, workspaceID)
	if err != nil {
		return empty, err
	}
	if err := prepareRequirementTypes(current, next); err != nil {
		return empty, err
	}
	saved, err := s.workspaces.SaveRequirementTypeSettings(workspaceID, next)
	if err != nil {
		return empty, err
	}
	if !saved {
		return empty, ErrRequirementTypesConflict
	}
	next.Version++
	s.auditor.LogEvent(logger.AuditEvent{
		UserID: actor.UserID, Username: actor.Username, IPAddress: actor.IPAddress, UserAgent: actor.UserAgent,
		ActionType: logger.ActionWorkspaceUpdate, ResourceType: logger.ResourceWorkspace,
		ResourceID: &workspaceID, ResourceName: keys.WorkspaceKey, Success: true,
		Details: mergeAuditDetails(map[string]any{"requirement_types_version": next.Version}, actor),
	})
	return next, nil
}
