package services

import (
	"encoding/json"

	"windshift/internal/logger"
	"windshift/internal/models"
	"windshift/internal/repository"
	"windshift/internal/sanitize"
)

type WorkspaceHTTPClientInput struct {
	Name      string                  `json:"name"`
	IsEnabled bool                    `json:"is_enabled"`
	Config    models.HTTPClientConfig `json:"config"`
}

func (s *ActionApplicationService) requireHTTPManagement(userID, workspaceID int) error {
	for _, key := range []string{models.PermissionActionManage, models.PermissionWorkspaceAdmin, models.PermissionActionCredentialManage} {
		if err := s.requireWorkspace(userID, workspaceID, key); err != nil {
			return err
		}
	}
	return nil
}

func (s *ActionApplicationService) ListHTTPClients(userID, workspaceID int) ([]*models.ActionCapability, error) {
	if err := s.requireHTTPManagement(userID, workspaceID); err != nil {
		return nil, err
	}
	clients, err := s.repo.ListWorkspaceHTTPClients(workspaceID)
	if err != nil {
		return nil, err
	}
	for _, c := range clients {
		if !ownsHTTPClient(c, workspaceID) {
			*c = models.ActionCapability{ID: c.ID, Name: c.Name, CapabilityType: c.CapabilityType, IsEnabled: c.IsEnabled, Config: "{}"}
		}
	}
	if clients == nil {
		clients = []*models.ActionCapability{}
	}
	return clients, nil
}

func ownsHTTPClient(c *models.ActionCapability, workspaceID int) bool {
	return c.CapabilityType == models.CapabilityHTTPClient && c.OwnerWorkspaceID != nil && *c.OwnerWorkspaceID == workspaceID &&
		!c.AppliesToAllWorkspaces && len(c.WorkspaceIDs) == 1 && c.WorkspaceIDs[0] == workspaceID
}

func (s *ActionApplicationService) GetHTTPClient(userID, workspaceID, id int) (*models.ActionCapability, error) {
	if err := s.requireHTTPManagement(userID, workspaceID); err != nil {
		return nil, err
	}
	c, err := s.repo.GetCapabilityByID(id)
	if err != nil {
		return nil, err
	}
	if !ownsHTTPClient(c, workspaceID) {
		return nil, ErrActionNotVisible
	}
	return c, nil
}

func (s *ActionApplicationService) SaveHTTPClient(userID, workspaceID, id int, actor AuditActor, input WorkspaceHTTPClientInput) (*models.ActionCapability, error) {
	c := &models.ActionCapability{CapabilityType: models.CapabilityHTTPClient, OwnerWorkspaceID: &workspaceID, WorkspaceIDs: []int{workspaceID}, CreatedBy: &userID}
	if id == 0 {
		if err := s.requireHTTPManagement(userID, workspaceID); err != nil {
			return nil, err
		}
	} else {
		existing, err := s.GetHTTPClient(userID, workspaceID, id)
		if err != nil {
			return nil, err
		}
		c = existing
	}
	sanitize.Apply(&input.Name, sanitize.PlainTextField)
	if input.Name == "" {
		return nil, &InvalidRequestError{Message: "Name is required"}
	}
	if err := ValidateHTTPClient(repository.NewActionCredentialRepository(s.db), input.Config, false, c.WorkspaceIDs, c.OwnerWorkspaceID); err != nil {
		return nil, &InvalidRequestError{Message: err.Error()}
	}
	config, err := json.Marshal(input.Config)
	if err != nil {
		return nil, err
	}
	c.Name, c.Config, c.IsEnabled = input.Name, string(config), input.IsEnabled
	event := logger.ActionAutomationCapabilityCreate
	if id == 0 {
		_, err = s.repo.CreateCapabilityWithWorkspaces(c, c.WorkspaceIDs)
	} else {
		event = logger.ActionAutomationCapabilityUpdate
		err = s.repo.UpdateCapability(c)
	}
	if err != nil {
		return nil, err
	}
	s.auditHTTPClient(actor, event, c)
	return c, nil
}

func (s *ActionApplicationService) DeleteHTTPClient(userID, workspaceID, id int, actor AuditActor) error {
	c, err := s.GetHTTPClient(userID, workspaceID, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteCapability(c.ID); err != nil {
		return err
	}
	s.auditHTTPClient(actor, logger.ActionAutomationCapabilityDelete, c)
	return nil
}

func (s *ActionApplicationService) auditHTTPClient(actor AuditActor, event string, c *models.ActionCapability) {
	emitServiceAudit(s.db, actor, event, logger.ResourceAutomationCapability, &c.ID, c.Name, map[string]any{
		"workspace_id": *c.OwnerWorkspaceID, "capability_type": c.CapabilityType, "is_enabled": c.IsEnabled,
	})
}
