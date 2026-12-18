package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"windshift/internal/database"
	"windshift/internal/itemevents"
	"windshift/internal/models"
	"windshift/internal/repository"
)

func (s *ApprovalService) RequestApproval(ctx context.Context, itemID, statusID, fromStatusID, triggeredByUserID int) (*models.ApprovalRequest, error) {
	item, err := repository.NewItemRepository(s.db).FindByID(itemID)
	if err != nil {
		return nil, fmt.Errorf("load item: %w", err)
	}
	ass, err := s.GetApprovalSetStatusForItem(ctx, item.WorkspaceID, item.ItemTypeID, statusID)
	if err != nil {
		return nil, fmt.Errorf("resolve approval set: %w", err)
	}
	if ass == nil {
		return nil, nil
	}
	return s.requestApprovalForItem(ctx, item, ass, fromStatusID, triggeredByUserID)
}

// requestApprovalForItem opens a request for an item and gating row the caller
// already resolved, avoiding a second item read on the transition path.
func (s *ApprovalService) requestApprovalForItem(ctx context.Context, item *models.Item, ass *models.ApprovalSetStatus, fromStatusID, triggeredByUserID int) (*models.ApprovalRequest, error) {
	requestID, err := database.WithTxResult(s.db, func(tx database.Tx) (int, error) {
		return s.openApproval(ctx, tx, item, ass, fromStatusID, triggeredByUserID)
	})
	if err != nil {
		return nil, err
	}
	return s.notifyOpened(ctx, requestID)
}

func (s *ApprovalService) openApproval(ctx context.Context, tx database.Tx, item *models.Item, ass *models.ApprovalSetStatus, fromStatusID, triggeredByUserID int) (int, error) {
	steps, err := repository.NewApprovalSetRepository(tx).FindStepsByStatusID(ctx, ass.ID)
	if err != nil {
		return 0, fmt.Errorf("load steps: %w", err)
	}
	if len(steps) == 0 {
		return 0, fmt.Errorf("approval status %d has no steps", ass.ID)
	}
	var fromStatusPtr *int
	if fromStatusID > 0 {
		fromStatusPtr = &fromStatusID
	}
	reqID, err := s.runtimeRepo.CreateRequest(ctx, tx, item.ID, ass.ID, ass.StatusID, fromStatusPtr, triggeredByUserID)
	if err != nil {
		return 0, fmt.Errorf("insert approval_request: %w", err)
	}

	now := time.Now().UTC()
	stepInstanceIDs := make([]int, len(steps))
	for i, step := range steps {
		startedAt := sql.NullTime{}
		if ass.StepMode == models.ApprovalStepModeParallel || i == 0 {
			startedAt = sql.NullTime{Time: now, Valid: true}
		}
		var dueAt sql.NullTime
		if step.EscalationAfterHours != nil && startedAt.Valid {
			dueAt = sql.NullTime{Time: now.Add(time.Duration(*step.EscalationAfterHours) * time.Hour), Valid: true}
		}
		sid, err := s.runtimeRepo.CreateStepInstance(ctx, tx, reqID, step.ID, step.DisplayOrder, startedAt, dueAt)
		if err != nil {
			return 0, fmt.Errorf("insert step instance: %w", err)
		}
		stepInstanceIDs[i] = sid
	}

	for i, step := range steps {
		startedNow := ass.StepMode == models.ApprovalStepModeParallel || i == 0
		if !startedNow {
			continue
		}
		if err := s.resolveAndSnapshotApprovers(ctx, tx, stepInstanceIDs[i], step, item, triggeredByUserID); err != nil {
			return 0, fmt.Errorf("resolve approvers (step %d): %w", step.DisplayOrder, err)
		}
	}

	if _, err := s.runtimeRepo.WriteDecision(ctx, tx, reqID, nil, nil, nil, models.ApprovalDecisionRequested, "", nil, map[string]any{
		"triggered_by_user_id": triggeredByUserID,
		"approval_set_status":  ass.ID,
		"step_mode":            ass.StepMode,
		"step_count":           len(steps),
	}); err != nil {
		return 0, err
	}
	return reqID, nil
}

func (s *ApprovalService) notifyOpened(ctx context.Context, requestID int) (*models.ApprovalRequest, error) {
	req, err := s.GetRequest(ctx, requestID)
	if err != nil {
		return nil, err
	}

	// Notifications: broadcast that the request opened, and (for sequential mode)
	// page the active step's approver pool. For parallel mode, page every step
	// instance's pool.
	if s.eventCoordinator != nil {
		fullItem, _ := repository.NewItemRepository(s.db).FindByIDWithDetails(req.ItemID)
		if fullItem != nil {
			s.eventCoordinator.EmitApprovalRequested(req, fullItem, req.TriggeredByUserID)
			for i := range req.StepInstances {
				si := &req.StepInstances[i]
				if si.Status != models.ApprovalStepStatusPending || si.StartedAt == nil {
					continue
				}
				userIDs := approverUserIDs(si.Approvers)
				customerIDs := approverPortalCustomerIDs(si.Approvers)
				s.eventCoordinator.EmitApprovalStepStarted(req, si, userIDs, customerIDs, fullItem, req.TriggeredByUserID)
			}
		}
	}
	return req, nil
}

// approverUserIDs extracts the internal user IDs from the active approvers of a
// step. Portal-customer approvers are skipped here — call approverPortalCustomerIDs
// for those.
func approverUserIDs(approvers []models.ApprovalStepApprover) []int {
	out := make([]int, 0, len(approvers))
	for _, a := range approvers {
		if a.IsActive && a.UserID != nil {
			out = append(out, *a.UserID)
		}
	}
	return out
}

// approverPortalCustomerIDs returns the active portal-customer ids of a step.
func approverPortalCustomerIDs(approvers []models.ApprovalStepApprover) []int {
	out := make([]int, 0, len(approvers))
	for _, a := range approvers {
		if a.IsActive && a.PortalCustomerID != nil {
			out = append(out, *a.PortalCustomerID)
		}
	}
	return out
}

// ----------------------------------------------------------------------------
// Decide: record an approver's decision and advance the state machine.
// ----------------------------------------------------------------------------

// DecideOptions are optional inputs to Decide.
type DecideOptions struct {
	// ItemRepo can be supplied to avoid re-instantiating it; nil is fine.
	ItemRepo *repository.ItemRepository
	// ChannelID scopes portal decisions to approval items in the resolved route
	// channel. Internal approval routes leave it nil.
	ChannelID *int
}

// Decide records a decision against the active step of an approval request. On
// final outcome, the decision, transition and any successor request commit together.
//
// decision must be one of: ApprovalDecisionApprove, ApprovalDecisionReject,
// ApprovalDecisionComment. (Delegate / cancel / refresh-approvers are separate
// methods so each can carry its own validation.) The comment is optional for
// approve/reject and required for a comment decision.
func (s *ApprovalService) Decide(ctx context.Context, requestID, actorUserID int, decision, comment string, opts DecideOptions) (*models.ApprovalDecision, *models.ApprovalRequest, error) {
	return s.decideAs(ctx, requestID, actorFromUser(actorUserID), decision, comment, opts)
}

// DecideAsCustomer is the portal-side entry point: a portal customer decides
// on an approval where they're in the active pool. Same state machine as the
// internal Decide, but actor attribution flows through actor_portal_customer_id.
func (s *ApprovalService) DecideAsCustomer(ctx context.Context, requestID, actorPortalCustomerID int, decision, comment string, opts DecideOptions) (*models.ApprovalDecision, *models.ApprovalRequest, error) {
	return s.decideAs(ctx, requestID, actorFromCustomer(actorPortalCustomerID), decision, comment, opts)
}

func (s *ApprovalService) decideAs(ctx context.Context, requestID int, actor approvalActor, decision, comment string, opts DecideOptions) (*models.ApprovalDecision, *models.ApprovalRequest, error) {
	switch decision {
	case models.ApprovalDecisionApprove, models.ApprovalDecisionReject:
		// ok — the comment is optional reasoning alongside the outcome.
	case models.ApprovalDecisionComment:
		// A comment decision carries no outcome, so an empty body would record
		// a blank entry on the timeline and notify the pool for nothing.
		if strings.TrimSpace(comment) == "" {
			return nil, nil, fmt.Errorf("a comment decision requires a comment")
		}
	default:
		return nil, nil, fmt.Errorf("invalid decision %q", decision)
	}

	itemRepo := opts.ItemRepo
	if itemRepo == nil {
		itemRepo = repository.NewItemRepository(s.db)
	}

	type decideOutcome struct {
		decision *models.ApprovalDecision
		advance  approvalAdvance
	}

	out, err := database.WithTxResult(s.db, func(tx database.Tx) (decideOutcome, error) {
		var zero decideOutcome
		var req *models.ApprovalRequest
		var err error
		if opts.ChannelID != nil {
			req, err = s.runtimeRepo.LoadRequestByIDInChannelInTx(ctx, tx, requestID, *opts.ChannelID)
		} else {
			req, err = s.runtimeRepo.LoadRequestByIDInTx(ctx, tx, requestID)
		}
		if err != nil {
			return zero, fmt.Errorf("load request: %w", err)
		}
		if req.Status != models.ApprovalRequestStatusPending {
			return zero, fmt.Errorf("approval request %d is not pending (status=%s)", requestID, req.Status)
		}

		stepInstance, err := s.findActiveStepForActor(ctx, tx, requestID, actor, decision == models.ApprovalDecisionComment)
		if err != nil {
			return zero, err
		}
		if stepInstance == nil {
			return zero, fmt.Errorf("actor is not an active approver of request %d", requestID)
		}

		step, err := s.templateRepo.FindStepByIDInTx(ctx, tx, stepInstance.ApprovalStepID)
		if err != nil {
			return zero, err
		}

		// Self-approval guard only applies to internal users — triggered_by_user_id
		// is users-only, so a customer-actor can never collide with it.
		if actor.UserID != nil && !step.AllowSelfApproval && *actor.UserID == req.TriggeredByUserID && decision != models.ApprovalDecisionComment {
			return zero, fmt.Errorf("self-approval is not allowed for this step")
		}

		if decision == models.ApprovalDecisionComment {
			commentDecision, err := s.runtimeRepo.WriteDecision(ctx, tx, requestID, &stepInstance.ID, actor.UserID, actor.PortalCustomerID, decision, comment, nil, nil)
			if err != nil {
				return zero, err
			}
			return decideOutcome{
				decision: commentDecision,
			}, nil
		}

		decisionRow, err := s.runtimeRepo.WriteDecision(ctx, tx, requestID, &stepInstance.ID, actor.UserID, actor.PortalCustomerID, decision, comment, nil, nil)
		if err != nil {
			return zero, err
		}

		advance, err := s.advanceForVotes(ctx, tx, req, stepInstance, step, actor, itemRepo)
		if err != nil {
			return zero, err
		}

		return decideOutcome{
			decision: decisionRow,
			advance:  advance,
		}, nil
	})
	if err != nil {
		return nil, nil, err
	}

	full, err := s.GetRequest(ctx, requestID)
	if err != nil {
		return nil, nil, err
	}
	s.emitDecisionEvents(out.decision, full, out.advance)
	s.publishAdvance(ctx, out.advance)
	return out.decision, full, nil
}

func (s *ApprovalService) advanceForVotes(ctx context.Context, tx database.Tx, req *models.ApprovalRequest, si *models.ApprovalStepInstance, step *models.ApprovalStep, actor approvalActor, items *repository.ItemRepository) (approvalAdvance, error) {
	status, err := s.evaluateStepStatus(ctx, tx, si.ID, step)
	if err != nil || status == models.ApprovalStepStatusPending {
		return approvalAdvance{}, err
	}
	if err := s.runtimeRepo.UpdateStepInstanceStatusComplete(ctx, tx, si.ID, status); err != nil {
		return approvalAdvance{}, err
	}
	return s.advanceRequestAfterStep(ctx, tx, req, si, status, actor, items)
}

// emitDecisionEvents fires post-commit notifications for a Decide call:
// always EmitApprovalDecided; if a new step just started (sequential mode
// advance only — parallel mode opens all steps at request time), emit
// EmitApprovalStepStarted for that step; if the request finalized, emit
// EmitApprovalCompleted.
func (s *ApprovalService) emitDecisionEvents(decision *models.ApprovalDecision, req *models.ApprovalRequest, advance approvalAdvance) {
	if s.eventCoordinator == nil || req == nil {
		return
	}
	item, err := repository.NewItemRepository(s.db).FindByIDWithDetails(req.ItemID)
	if err != nil || item == nil {
		return
	}
	s.eventCoordinator.EmitApprovalDecided(req, decision, item)
	actorUserID := 0
	if decision != nil && decision.ActorUserID != nil {
		actorUserID = *decision.ActorUserID
	}
	s.emitAdvanceEvents(req, item, advance, actorUserID)
}

func (s *ApprovalService) emitAdvanceEvents(req *models.ApprovalRequest, item *models.Item, advance approvalAdvance, actorUserID int) {
	if advance.startedStepID != nil {
		for i := range req.StepInstances {
			si := &req.StepInstances[i]
			if si.ID != *advance.startedStepID {
				continue
			}
			s.eventCoordinator.EmitApprovalStepStarted(req, si, approverUserIDs(si.Approvers), approverPortalCustomerIDs(si.Approvers), item, actorUserID)
			break
		}
	}

	if advance.transitionedItemID != 0 {
		s.eventCoordinator.EmitApprovalCompleted(req, item, actorUserID)
	}
}

type approvalAdvance struct {
	startedStepID      *int
	transitionedItemID int
	successorID        int
}

func (s *ApprovalService) publishAdvance(ctx context.Context, advance approvalAdvance) {
	if advance.transitionedItemID != 0 {
		PublishItemChange(advance.transitionedItemID)
	}
	if advance.successorID != 0 && s.eventCoordinator != nil {
		if _, err := s.notifyOpened(ctx, advance.successorID); err != nil {
			slog.Error("notify successor approval", "request_id", advance.successorID, "error", err)
		}
	}
}

// advanceRequestAfterStep starts sequential successors or finalizes requests.
// Parallel rejection skips peers; parallel approval waits for every step.
func (s *ApprovalService) advanceRequestAfterStep(ctx context.Context, tx database.Tx, req *models.ApprovalRequest, stepInstance *models.ApprovalStepInstance, stepStatus string, actor approvalActor, itemRepo *repository.ItemRepository) (approvalAdvance, error) {
	var advance approvalAdvance
	ass, err := s.templateRepo.FindStatusByIDInTx(ctx, tx, req.ApprovalSetStatusID)
	if err != nil {
		return advance, err
	}

	if stepStatus == models.ApprovalStepStatusRejected {
		if ass.StepMode == models.ApprovalStepModeParallel {
			if err := s.runtimeRepo.SkipPendingPeerSteps(ctx, tx, req.ID, stepInstance.ID); err != nil {
				return advance, err
			}
		}
		return s.finalizeRequest(ctx, tx, req, ass, models.ApprovalRequestStatusRejected, ass.DenyTransitionID, actor, itemRepo)
	}
	if ass.StepMode == models.ApprovalStepModeParallel {
		pending, total, err := s.runtimeRepo.CountStepStates(ctx, tx, req.ID)
		if err != nil || pending > 0 {
			return advance, err
		}
		if total == 0 {
			return advance, errors.New("parallel approval has no step instances")
		}
		return s.finalizeRequest(ctx, tx, req, ass, models.ApprovalRequestStatusApproved, ass.ApproveTransitionID, actor, itemRepo)
	}

	nextStepInstanceID, nextStepID, found, err := s.runtimeRepo.FindNextPendingStep(ctx, tx, req.ID)
	if err != nil {
		return advance, err
	}
	if !found {
		return s.finalizeRequest(ctx, tx, req, ass, models.ApprovalRequestStatusApproved, ass.ApproveTransitionID, actor, itemRepo)
	}

	now := time.Now().UTC()
	nextStep, err := s.templateRepo.FindStepByIDInTx(ctx, tx, nextStepID)
	if err != nil {
		return advance, err
	}
	var dueAt sql.NullTime
	if nextStep.EscalationAfterHours != nil {
		dueAt = sql.NullTime{Time: now.Add(time.Duration(*nextStep.EscalationAfterHours) * time.Hour), Valid: true}
	}
	if err := s.runtimeRepo.StartStepInstance(ctx, tx, nextStepInstanceID, now, dueAt); err != nil {
		return advance, err
	}

	item, err := itemRepo.FindByIDForUpdate(tx, req.ItemID)
	if err != nil {
		return advance, fmt.Errorf("reload item: %w", err)
	}
	if err := s.resolveAndSnapshotApprovers(ctx, tx, nextStepInstanceID, *nextStep, item, req.TriggeredByUserID); err != nil {
		return advance, fmt.Errorf("snapshot next-step approvers: %w", err)
	}
	advance.startedStepID = &nextStepInstanceID
	return advance, nil
}

// finalizeRequest closes the old gate before opening the destination gate in the same transaction.
func (s *ApprovalService) finalizeRequest(ctx context.Context, tx database.Tx, req *models.ApprovalRequest, ass *models.ApprovalSetStatus, finalStatus string, transitionID int, actor approvalActor, itemRepo *repository.ItemRepository) (approvalAdvance, error) {
	var advance approvalAdvance
	_, toStatusID, err := s.runtimeRepo.GetTransitionEndpoints(ctx, tx, transitionID)
	if err != nil {
		return advance, fmt.Errorf("load transition: %w", err)
	}
	item, err := itemRepo.FindByIDForUpdate(tx, req.ItemID)
	if err != nil {
		return advance, err
	}
	if item.StatusID == nil || *item.StatusID != ass.StatusID {
		return advance, errors.New("item has left its approval status")
	}

	if err := s.runtimeRepo.UpdateRequestStatusComplete(ctx, tx, req.ID, finalStatus); err != nil {
		return advance, fmt.Errorf("finalize request: %w", err)
	}

	historyActor := req.TriggeredByUserID
	metadata := itemevents.System("approval")
	if actor.UserID != nil && *actor.UserID > 0 {
		historyActor = *actor.UserID
		metadata = itemevents.User(*actor.UserID, "approval")
	} else if actor.PortalCustomerID != nil {
		metadata = itemevents.PortalCustomer(*actor.PortalCustomerID, "approval")
	}
	if err := s.workflowService.commitLockedTransition(ctx, tx, itemRepo, item, ass.StatusID, toStatusID, historyActor, metadata); err != nil {
		return advance, fmt.Errorf("commit driven transition: %w", err)
	}

	if _, err := s.runtimeRepo.WriteDecision(ctx, tx, req.ID, nil, nil, nil, models.ApprovalDecisionCompleted, "", nil, map[string]any{
		"final_status":  finalStatus,
		"transition_id": transitionID,
		"to_status_id":  toStatusID,
	}); err != nil {
		return advance, err
	}
	advance.transitionedItemID = req.ItemID
	if toStatusID != ass.StatusID {
		advance.successorID, err = s.openSuccessor(ctx, tx, item, ass.StatusID, historyActor)
	}
	return advance, err
}

func (s *ApprovalService) openSuccessor(ctx context.Context, tx database.Tx, item *models.Item, fromStatusID, actorID int) (int, error) {
	templates := repository.NewApprovalSetRepository(tx)
	setID, err := templates.ResolveForWorkspace(ctx, item.WorkspaceID, item.ItemTypeID)
	if err != nil || setID == nil {
		return 0, err
	}
	return s.openForSet(ctx, tx, item, *setID, fromStatusID, actorID)
}

func (s *ApprovalService) openForSet(ctx context.Context, tx database.Tx, item *models.Item, setID, fromStatusID, actorID int) (int, error) {
	next, err := repository.NewApprovalSetRepository(tx).FindActiveStatusBySetAndStatus(ctx, setID, *item.StatusID)
	if err != nil || next == nil {
		return 0, err
	}
	return s.openApproval(ctx, tx, item, next, fromStatusID, actorID)
}

func (s *ApprovalService) leaveStatus(ctx context.Context, tx database.Tx, itemID, toStatusID, actorID int) (int, error) {
	id, gated, err := s.runtimeRepo.LockTransitionApproval(ctx, tx, itemID, toStatusID)
	if err != nil || id == 0 {
		return 0, err
	}
	if gated {
		return 0, &TransitionRejection{
			Code:    "approval_must_decide",
			Message: "this transition is driven by an in-flight approval; decide the approval instead",
			Details: map[string]any{"approval_request_id": id},
		}
	}
	if err := s.runtimeRepo.UpdateRequestStatusComplete(ctx, tx, id, models.ApprovalRequestStatusCancelled); err != nil {
		return 0, err
	}
	var actor *int
	if actorID > 0 {
		actor = &actorID
	}
	_, err = s.runtimeRepo.WriteDecision(ctx, tx, id, nil, actor, nil, models.ApprovalDecisionCancel, "", nil, map[string]any{
		"reason": "left_status", "skipped_revert_reason": "status_drift",
	})
	return id, err
}

func (s *ApprovalService) notifyTransition(ctx context.Context, canceled, opened, actorID int, item *models.Item) {
	if s == nil || s.eventCoordinator == nil {
		return
	}
	if canceled != 0 {
		if req, err := s.GetRequest(ctx, canceled); err == nil {
			s.eventCoordinator.EmitApprovalCancelled(req, item, "left_status", actorID)
		}
	}
	if opened != 0 {
		if _, err := s.notifyOpened(ctx, opened); err != nil {
			slog.Error("notify approval entry", "request_id", opened, "error", err)
		}
	}
}

// ----------------------------------------------------------------------------
// Cancel: caller-initiated termination of a pending request.
// ----------------------------------------------------------------------------

// Cancel marks a pending request canceled. reason is a short string surfaced
// in the audit log: "left_status", "manual", "superseded", etc.
//
// Cancel also reverts the item to the status it was in before the inbound
// approval-triggering transition (snapshotted in approval_requests.from_status_id),
// so the item is never left stuck in the gated status with no active gate.
// The revert is skipped — and the reason recorded in audit metadata — when:
//   - from_status_id is NULL (request pre-dates the column, or the prior
//     status was deleted; the FK is ON DELETE SET NULL), or
//   - the item has since drifted to a different status (already left the gated one).
//
// The revert bypasses entry hooks so it cannot reopen the previous approval.
func (s *ApprovalService) Cancel(ctx context.Context, requestID, actorUserID int, comment, reason string) error {
	if s == nil {
		return nil
	}
	type cancelOutcome struct {
		ran        bool
		itemID     int
		toStatusID int
		revertTo   int
	}

	outcome, err := database.WithTxResult(s.db, func(tx database.Tx) (cancelOutcome, error) {
		var out cancelOutcome
		req, err := s.runtimeRepo.LoadRequestByIDInTx(ctx, tx, requestID)
		if err != nil {
			return out, err
		}
		if req.Status != models.ApprovalRequestStatusPending {
			return out, nil // already finalized; nothing to do
		}
		out.itemID = req.ItemID
		out.toStatusID = req.StatusID

		if err := s.runtimeRepo.UpdateRequestStatusComplete(ctx, tx, requestID, models.ApprovalRequestStatusCancelled); err != nil {
			return out, err
		}

		auditMeta := map[string]any{"reason": reason}
		if req.FromStatusID == nil {
			auditMeta["skipped_revert_reason"] = "pre_migration"
		} else {
			itemRepo := repository.NewItemRepository(s.db)
			item, err := itemRepo.FindByIDForUpdate(tx, req.ItemID)
			if err != nil {
				return out, fmt.Errorf("load item status: %w", err)
			}
			if item.StatusID == nil || *item.StatusID != req.StatusID {
				auditMeta["skipped_revert_reason"] = "status_drift"
			} else {
				out.revertTo = *req.FromStatusID
				metadata := itemEventMetadata(actorUserID, "approval", nil)
				if err := s.workflowService.commitLockedTransition(ctx, tx, itemRepo, item, req.StatusID, out.revertTo, actorUserID, metadata); err != nil {
					return out, fmt.Errorf("revert item status: %w", err)
				}
				auditMeta["reverted_to_status_id"] = out.revertTo
			}
		}

		actor := &actorUserID
		if actorUserID == 0 {
			actor = nil
		}
		if _, err := s.runtimeRepo.WriteDecision(ctx, tx, requestID, nil, actor, nil, models.ApprovalDecisionCancel, comment, nil, auditMeta); err != nil {
			return out, err
		}
		out.ran = true
		return out, nil
	})
	if err != nil {
		return err
	}
	if !outcome.ran {
		return nil
	}

	// Live-update publish (WI-483): the cancel committed; if it reverted the
	// item's status, announce the change independently of the coordinator.
	if outcome.revertTo != 0 {
		PublishItemChange(outcome.itemID)
	}

	if s.eventCoordinator != nil {
		req, err := s.GetRequest(ctx, requestID)
		if err == nil && req != nil {
			item, _ := repository.NewItemRepository(s.db).FindByIDWithDetails(req.ItemID)
			if item != nil {
				s.eventCoordinator.EmitApprovalCancelled(req, item, reason, actorUserID)
				if outcome.revertTo != 0 {
					oldStatus := outcome.toStatusID
					newStatus := outcome.revertTo
					s.eventCoordinator.EmitStatusChanged(item, &oldStatus, &newStatus, actorUserID)
				}
			}
		}
	}
	return nil
}

// Escalate handles timeout or admin escalation. Reassignment updates the
// approver pool and re-arms its deadline; skip and reject advance or reject the
// request. No longer-pending steps are no-ops.
