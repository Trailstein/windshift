package services

import (
	"errors"
	"regexp"
	"strings"

	"windshift/internal/database"
	"windshift/internal/logger"
	"windshift/internal/models"
	"windshift/internal/repository"
)

// RequirementView is the application-level response envelope for requirements.
type RequirementView struct {
	models.Requirement
	Key             string             `json:"key"`
	PageTitle       string             `json:"page_title"`
	PageID          int                `json:"page_id"`
	ParentID        *int               `json:"parent_id"`
	Depth           int                `json:"depth"`
	Labels          []models.PageLabel `json:"labels"`
	LinkedItemCount int                `json:"linked_item_count"`
	LinkedTestCount int                `json:"linked_test_count"`
	IsTestCovered   bool               `json:"is_test_covered"`
}

// RequirementKeyView is a minimal requirement identity for navigation maps.
type RequirementKeyView struct {
	PageID            int    `json:"page_id"`
	RequirementNumber int    `json:"requirement_number"`
	RequirementType   string `json:"requirement_type"`
	Key               string `json:"key"`
}

// RequirementApplicationService composes requirement domain operations with
// page ACL checks and audit emission.
type RequirementApplicationService struct {
	requirements *RequirementService
	pages        *PageService
	pageApp      *PageApplicationService
	pageAuth     *PagePermissionService
	workspaces   *repository.WorkspaceRepository
	auditor      *logger.Auditor
}

// NewRequirementApplicationService creates a RequirementApplicationService.
func NewRequirementApplicationService(
	requirements *RequirementService,
	pages *PageService,
	pageApp *PageApplicationService,
	pageAuth *PagePermissionService,
	workspaces *repository.WorkspaceRepository,
	auditor *logger.Auditor,
) *RequirementApplicationService {
	return &RequirementApplicationService{
		requirements: requirements,
		pages:        pages,
		pageApp:      pageApp,
		pageAuth:     pageAuth,
		workspaces:   workspaces,
		auditor:      auditor,
	}
}

func requireRequirementsEnabled(db database.Database, workspaceID int) error {
	config, err := repository.NewBoardConfigurationRepository(db).GetByWorkspaceID(workspaceID)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrRequirementNotFound
	}
	if err != nil {
		return err
	}
	if _, enabled := config.ViewSettings.EnabledViewSet()["requirements"]; !enabled {
		return ErrRequirementNotFound
	}
	return nil
}

var (
	requirementSegmentPattern     = regexp.MustCompile(`^[A-Z][A-Z0-9]{0,7}$`)
	ErrRequirementSegmentInvalid  = errors.New("requirement key segment must be 1–8 letters or digits, starting with a letter")
	ErrRequirementSegmentConflict = errors.New("refresh the key settings and confirm the change to existing keys")
)

func (s *RequirementApplicationService) KeySettings(userID, workspaceID int) (models.RequirementKeySettings, error) {
	if err := requireRequirementsEnabled(s.requirements.db, workspaceID); err != nil {
		return models.RequirementKeySettings{}, err
	}
	admin, err := s.pageAuth.HasWorkspacePermissionFor(userID, workspaceID, models.PermissionWorkspaceAdmin)
	if err != nil {
		return models.RequirementKeySettings{}, err
	}
	if !admin {
		return models.RequirementKeySettings{}, ErrRequirementNotFound
	}
	return s.workspaces.RequirementKeySettings(workspaceID)
}

func (s *RequirementApplicationService) SetKeySegment(actor AuditActor, workspaceID int, previous, segment string, confirmed bool) (models.RequirementKeySettings, error) {
	settings, err := s.KeySettings(actor.UserID, workspaceID)
	if err != nil {
		return models.RequirementKeySettings{}, err
	}
	segment = strings.ToUpper(strings.TrimSpace(segment))
	if !requirementSegmentPattern.MatchString(segment) {
		return models.RequirementKeySettings{}, ErrRequirementSegmentInvalid
	}
	if settings.Segment == segment {
		return settings, nil
	}
	if previous != settings.Segment {
		return models.RequirementKeySettings{}, ErrRequirementSegmentConflict
	}
	changed, err := s.workspaces.SetRequirementKeySegment(workspaceID, previous, segment, confirmed)
	if err != nil {
		return models.RequirementKeySettings{}, err
	}
	if !changed {
		return models.RequirementKeySettings{}, ErrRequirementSegmentConflict
	}
	s.auditor.LogEvent(logger.AuditEvent{
		UserID: actor.UserID, Username: actor.Username, IPAddress: actor.IPAddress, UserAgent: actor.UserAgent,
		ActionType: logger.ActionWorkspaceUpdate, ResourceType: logger.ResourceWorkspace,
		ResourceID: &workspaceID, ResourceName: settings.WorkspaceKey, Success: true,
		Details: mergeAuditDetails(map[string]any{"previous_requirement_segment": previous, "requirement_segment": segment}, actor),
	})
	settings.Segment = segment
	return settings, nil
}

// List returns visible requirements in a workspace and the ACL-aware total for the filter.
func (s *RequirementApplicationService) List(userID, workspaceID int, filter RequirementListFilter) ([]RequirementView, int, error) {
	if err := requireRequirementsEnabled(s.requirements.db, workspaceID); err != nil {
		return nil, 0, err
	}
	visiblePageIDs, err := s.visiblePageIDsForFilter(userID, workspaceID, filter)
	if err != nil {
		return nil, 0, err
	}
	total := len(visiblePageIDs)
	if total == 0 {
		return []RequirementView{}, 0, nil
	}

	start := filter.Offset
	if start > total {
		start = total
	}
	end := total
	if filter.Limit > 0 && start+filter.Limit < end {
		end = start + filter.Limit
	}
	pageSlice := visiblePageIDs[start:end]
	if len(pageSlice) == 0 {
		return []RequirementView{}, total, nil
	}

	rows, err := s.requirements.ListByPageIDs(workspaceID, pageSlice)
	if err != nil {
		return nil, 0, err
	}
	keys, err := s.workspaces.RequirementKeySettings(workspaceID)
	if err != nil {
		return nil, 0, err
	}

	views := make([]RequirementView, 0, len(rows))
	for _, row := range rows {
		views = append(views, requirementViewFromRow(row, keys))
	}
	if err := s.preloadViewLabels(views); err != nil {
		return nil, 0, err
	}
	return views, total, nil
}

// preloadViewLabels attaches page labels to requirement views in one query so
// the registry tree can filter by label like the paginated list does.
func (s *RequirementApplicationService) preloadViewLabels(views []RequirementView) error {
	if len(views) == 0 {
		return nil
	}
	pages := make([]models.Page, len(views))
	index := make(map[int]int, len(views))
	for i := range views {
		pages[i] = models.Page{ID: views[i].PageID}
		index[views[i].PageID] = i
	}
	if err := s.pages.PreloadLabels(pages); err != nil {
		return err
	}
	for i := range pages {
		views[index[pages[i].ID]].Labels = pages[i].Labels
	}
	return nil
}

// ListTree returns every visible requirement in a workspace, unpaginated, so
// the registry can render the full requirement hierarchy. Ordering follows
// requirement number; the caller derives the tree from parent_id.
func (s *RequirementApplicationService) ListTree(userID, workspaceID int) ([]RequirementView, error) {
	views, _, err := s.List(userID, workspaceID, RequirementListFilter{})
	if err != nil {
		return nil, err
	}
	return views, nil
}

// ListKeys returns visible requirement keys for navigation maps.
func (s *RequirementApplicationService) ListKeys(userID, workspaceID int) ([]RequirementKeyView, error) {
	if err := requireRequirementsEnabled(s.requirements.db, workspaceID); err != nil {
		return nil, err
	}
	rows, err := s.requirements.ListKeys(workspaceID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []RequirementKeyView{}, nil
	}

	pageIDs := make([]int, len(rows))
	for i := range rows {
		pageIDs[i] = rows[i].PageID
	}
	visible, err := s.pageAuth.ListVisiblePageIDs(userID, workspaceID, pageIDs)
	if err != nil {
		return nil, err
	}
	keys, err := s.workspaces.RequirementKeySettings(workspaceID)
	if err != nil {
		return nil, err
	}

	out := make([]RequirementKeyView, 0, len(rows))
	for _, row := range rows {
		if !visible[row.PageID] {
			continue
		}
		out = append(out, RequirementKeyView{
			PageID:            row.PageID,
			RequirementNumber: row.RequirementNumber,
			RequirementType:   row.RequirementType,
			Key:               keys.Format(row.RequirementNumber),
		})
	}
	return out, nil
}

func (s *RequirementApplicationService) visiblePageIDsForFilter(userID, workspaceID int, filter RequirementListFilter) ([]int, error) {
	pageIDs, err := s.requirements.ListPageIDs(workspaceID, filter)
	if err != nil {
		return nil, err
	}
	if len(pageIDs) == 0 {
		return nil, nil
	}
	visible, err := s.pageAuth.ListVisiblePageIDs(userID, workspaceID, pageIDs)
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(pageIDs))
	for _, pageID := range pageIDs {
		if visible[pageID] {
			out = append(out, pageID)
		}
	}
	return out, nil
}

// GetByPage returns the requirement backing a page when the caller can view it.
func (s *RequirementApplicationService) GetByPage(userID, workspaceID, pageID int) (*RequirementView, error) {
	if err := s.requirePageOp(userID, workspaceID, pageID, PageOpView); err != nil {
		return nil, err
	}
	req, err := s.requirements.GetByPageID(pageID)
	if err != nil {
		return nil, err
	}
	if req.WorkspaceID != workspaceID {
		return nil, ErrRequirementNotFound
	}
	if req.Demoted {
		if err := s.requirePageOp(userID, workspaceID, pageID, PageOpEdit); err != nil {
			return nil, err
		}
	}
	return s.buildView(req)
}

// Get returns one requirement when the caller can view its backing page.
func (s *RequirementApplicationService) Get(userID, workspaceID, number int) (*RequirementView, error) {
	req, err := s.requirements.GetByWorkspaceAndNumber(workspaceID, number)
	if err != nil {
		return nil, err
	}
	if err := s.requirePageOp(userID, workspaceID, req.PageID, PageOpView); err != nil {
		return nil, err
	}
	return s.buildView(req)
}

// Create validates page permissions, creates the requirement, and emits audit.
func (s *RequirementApplicationService) Create(actor AuditActor, in CreateRequirementInput) (*RequirementView, error) {
	if err := requireRequirementsEnabled(s.requirements.db, in.WorkspaceID); err != nil {
		return nil, err
	}
	allowed, err := s.canCreate(actor.UserID, in.WorkspaceID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrRequirementNotFound
	}
	if in.ParentID != nil {
		if err := s.requirePageOp(actor.UserID, in.WorkspaceID, *in.ParentID, PageOpEdit); err != nil {
			if errors.Is(err, ErrPageNotFound) {
				return nil, ErrRequirementNotFound
			}
			return nil, err
		}
	}

	req, err := s.requirements.Create(actor.UserID, in)
	if err != nil {
		return nil, err
	}
	view, err := s.buildView(req)
	if err != nil {
		return nil, err
	}
	s.emitAudit(actor, logger.ActionRequirementCreate, req.ID, view.Key, map[string]any{
		"requirement_number": req.RequirementNumber,
		"page_id":            req.PageID,
	})
	return view, nil
}

// Promote upgrades an existing page after page.edit on the backing page.
func (s *RequirementApplicationService) Promote(actor AuditActor, workspaceID, pageID int, requirementType, status string, ownerID *int) (*RequirementView, error) {
	if err := s.requirePageOp(actor.UserID, workspaceID, pageID, PageOpEdit); err != nil {
		return nil, err
	}
	req, err := s.requirements.Promote(actor.UserID, pageID, requirementType, status, ownerID)
	if err != nil {
		return nil, err
	}
	view, err := s.buildView(req)
	if err != nil {
		return nil, err
	}
	s.emitAudit(actor, logger.ActionRequirementPromote, req.ID, view.Key, map[string]any{
		"requirement_number": req.RequirementNumber,
		"page_id":            req.PageID,
	})
	return view, nil
}

// Update applies mutable metadata after page.edit on the backing page.
func (s *RequirementApplicationService) Update(actor AuditActor, workspaceID, number int, patch RequirementUpdateInput) (*RequirementView, error) {
	req, err := s.requirements.GetByWorkspaceAndNumber(workspaceID, number)
	if err != nil {
		return nil, err
	}
	if err := s.requirePageOp(actor.UserID, workspaceID, req.PageID, PageOpEdit); err != nil {
		return nil, err
	}

	updated, err := s.requirements.Update(actor.UserID, workspaceID, number, patch)
	if err != nil {
		return nil, err
	}
	view, err := s.buildView(updated)
	if err != nil {
		return nil, err
	}
	s.emitAudit(actor, logger.ActionRequirementUpdate, updated.ID, view.Key, map[string]any{
		"demoted":            patch.Demote,
		"requirement_number": updated.RequirementNumber,
		"page_id":            updated.PageID,
	})
	return view, nil
}

// MoveRequirementInput carries a requirement's new position in the
// page tree. ParentID can be any eligible page, or nil for the top level.
type MoveRequirementInput struct {
	ParentID      *int
	PrevSiblingID *int
	NextSiblingID *int
}

// Move uses the same hierarchy and permissions as Pages.
func (s *RequirementApplicationService) Move(actor AuditActor, workspaceID, number int, in MoveRequirementInput) (*RequirementView, error) {
	req, err := s.requirements.GetByWorkspaceAndNumber(workspaceID, number)
	if err != nil {
		return nil, err
	}
	if err := s.requirePageOp(actor.UserID, workspaceID, req.PageID, PageOpEdit); err != nil {
		return nil, err
	}
	if in.ParentID != nil && *in.ParentID == req.PageID {
		return nil, ErrRequirementMoveIntoSelf
	}
	if _, err := s.pageApp.Move(actor, workspaceID, req.PageID, nil, in.ParentID, in.PrevSiblingID, in.NextSiblingID); err != nil {
		return nil, err
	}
	view, err := s.buildView(req)
	if err != nil {
		return nil, err
	}
	s.emitAudit(actor, logger.ActionRequirementUpdate, req.ID, view.Key, map[string]any{
		"requirement_number": req.RequirementNumber,
		"page_id":            req.PageID,
		"parent_id":          in.ParentID,
	})
	return view, nil
}

// ListHistory returns metadata history when the caller can view the backing page.
func (s *RequirementApplicationService) ListHistory(userID, workspaceID, number int) ([]models.RequirementHistoryEntry, error) {
	req, err := s.requirements.GetByWorkspaceAndNumber(workspaceID, number)
	if err != nil {
		return nil, err
	}
	if err := s.requirePageOp(userID, workspaceID, req.PageID, PageOpView); err != nil {
		return nil, err
	}
	return s.requirements.ListHistory(req.ID)
}

func (s *RequirementApplicationService) buildView(req *models.Requirement) (*RequirementView, error) {
	page, err := s.pages.GetByID(req.PageID)
	if err != nil {
		return nil, err
	}
	keys, err := s.workspaces.RequirementKeySettings(req.WorkspaceID)
	if err != nil {
		return nil, err
	}
	counts, err := s.requirements.GetLinkCountsByPageID(req.PageID)
	if err != nil {
		return nil, err
	}
	if err := s.pages.PreloadLabelsForPage(page); err != nil {
		return nil, err
	}
	return &RequirementView{
		Requirement:     *req,
		Key:             keys.Format(req.RequirementNumber),
		PageTitle:       page.Title,
		PageID:          req.PageID,
		ParentID:        page.ParentID,
		Depth:           page.Depth,
		Labels:          page.Labels,
		LinkedItemCount: counts.LinkedItemCount,
		LinkedTestCount: counts.LinkedTestCount,
		IsTestCovered:   counts.LinkedTestCount > 0,
	}, nil
}

func requirementViewFromRow(row repository.RequirementListRow, keys models.RequirementKeySettings) RequirementView {
	return RequirementView{
		Requirement:     row.Requirement,
		Key:             keys.Format(row.Requirement.RequirementNumber),
		PageTitle:       row.PageTitle,
		PageID:          row.Requirement.PageID,
		ParentID:        row.PageParentID,
		Depth:           row.PageDepth,
		LinkedItemCount: row.LinkedItemCount,
		LinkedTestCount: row.LinkedTestCount,
		IsTestCovered:   row.LinkedTestCount > 0,
	}
}

func (s *RequirementApplicationService) canCreate(userID, workspaceID int) (bool, error) {
	for _, key := range []string{models.PermissionPageCreate, models.PermissionPageAdmin, models.PermissionWorkspaceAdmin} {
		has, err := s.pageAuth.HasWorkspacePermissionFor(userID, workspaceID, key)
		if err != nil {
			return false, err
		}
		if has {
			return true, nil
		}
	}
	return false, nil
}

func (s *RequirementApplicationService) requirePageOp(userID, workspaceID, pageID int, op string) error {
	if err := requireRequirementsEnabled(s.requirements.db, workspaceID); err != nil {
		return err
	}
	allowed, err := s.pageAuth.Can(userID, workspaceID, pageID, op)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrRequirementNotFound
	}
	return nil
}

func (s *RequirementApplicationService) emitAudit(actor AuditActor, action string, requirementID int, resourceName string, extra map[string]any) {
	id := requirementID
	s.auditor.LogEvent(logger.AuditEvent{
		UserID:       actor.UserID,
		Username:     actor.Username,
		IPAddress:    actor.IPAddress,
		UserAgent:    actor.UserAgent,
		ActionType:   action,
		ResourceType: logger.ResourceRequirement,
		ResourceID:   &id,
		ResourceName: resourceName,
		Details:      mergeAuditDetails(extra, actor),
		Success:      true,
	})
}
