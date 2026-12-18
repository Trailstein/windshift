package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"windshift/internal/database"
	"windshift/internal/models"
	"windshift/internal/repository"
)

func (s *ApprovalService) lockStep(ctx context.Context, tx database.Tx, id int) (*models.ApprovalRequest, *models.ApprovalStepInstance, error) {
	requestID, err := s.runtimeRepo.GetRequestIDForStep(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.runtimeRepo.LoadRequestByIDInTx(ctx, tx, requestID)
	if err != nil {
		return nil, nil, err
	}
	step, err := s.runtimeRepo.LoadStepInstanceByIDInTx(ctx, tx, id)
	return req, step, err
}

func (s *ApprovalService) Escalate(ctx context.Context, stepInstanceID, actorUserID int, reason string) error {
	return s.escalate(ctx, stepInstanceID, actorUserID, reason, false)
}

func (s *ApprovalService) escalate(ctx context.Context, stepInstanceID, actorUserID int, reason string, dueOnly bool) error {
	itemRepo := repository.NewItemRepository(s.db)

	type escalateOutcome struct {
		ran            bool
		action         string
		newApproverIDs []int
		newCustomerIDs []int
		advance        approvalAdvance
		stepInstanceID int
		requestID      int
	}

	outcome, err := database.WithTxResult(s.db, func(tx database.Tx) (escalateOutcome, error) {
		var out escalateOutcome
		req, si, err := s.lockStep(ctx, tx, stepInstanceID)
		if errors.Is(err, repository.ErrNotFound) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		if req.Status != models.ApprovalRequestStatusPending || si.Status != models.ApprovalStepStatusPending || si.StartedAt == nil {
			return out, nil
		}
		if dueOnly && (si.EscalationDueAt == nil || si.EscalationDueAt.After(time.Now())) {
			return out, nil
		}

		step, err := s.templateRepo.FindStepByIDInTx(ctx, tx, si.ApprovalStepID)
		if err != nil {
			return out, err
		}

		action := step.EscalationAction
		if action == "" {
			action = models.ApprovalEscalationActionReassign
		}

		var actor *int
		if actorUserID > 0 {
			actor = &actorUserID
		}

		switch action {
		case models.ApprovalEscalationActionReassign:
			newApproverIDs, newCustomerIDs, err := s.escalateReassign(ctx, tx, si, step, req, actor, reason)
			if err != nil {
				return out, err
			}
			out.ran = true
			out.action = action
			out.newApproverIDs = newApproverIDs
			out.newCustomerIDs = newCustomerIDs
			out.stepInstanceID = si.ID
			out.requestID = req.ID
			out.advance, err = s.advanceForVotes(ctx, tx, req, si, step, approvalActor{}, itemRepo)
			return out, err

		case models.ApprovalEscalationActionSkipStep:
			if err := s.runtimeRepo.MarkStepEscalated(ctx, tx, si.ID, models.ApprovalStepStatusEscalated); err != nil {
				return out, err
			}
			if _, err := s.runtimeRepo.WriteDecision(ctx, tx, req.ID, &si.ID, actor, nil, models.ApprovalDecisionEscalate, "", nil, map[string]any{
				"reason":     reason,
				"action":     action,
				"resolution": "skip_step",
			}); err != nil {
				return out, err
			}
			out.advance, err = s.advanceRequestAfterStep(ctx, tx, req, si, models.ApprovalStepStatusApproved, actorFromUser(actorUserID), itemRepo)
			if err != nil {
				return out, err
			}
			out.ran = true
			out.action = action
			out.stepInstanceID = si.ID
			out.requestID = req.ID
			return out, nil

		case models.ApprovalEscalationActionAutoReject:
			if err := s.runtimeRepo.MarkStepEscalated(ctx, tx, si.ID, models.ApprovalStepStatusRejected); err != nil {
				return out, err
			}
			if _, err := s.runtimeRepo.WriteDecision(ctx, tx, req.ID, &si.ID, actor, nil, models.ApprovalDecisionEscalate, "", nil, map[string]any{
				"reason":     reason,
				"action":     action,
				"resolution": "auto_reject",
			}); err != nil {
				return out, err
			}
			out.advance, err = s.advanceRequestAfterStep(ctx, tx, req, si, models.ApprovalStepStatusRejected, actorFromUser(actorUserID), itemRepo)
			if err != nil {
				return out, err
			}
			out.ran = true
			out.action = action
			out.stepInstanceID = si.ID
			out.requestID = req.ID
			return out, nil
		}
		return out, fmt.Errorf("unknown escalation_action %q", action)
	})
	if err != nil {
		return err
	}
	if !outcome.ran {
		return nil
	}

	s.publishAdvance(ctx, outcome.advance)
	if s.eventCoordinator != nil {
		req, _ := s.GetRequest(ctx, outcome.requestID)
		if req == nil {
			return nil
		}
		item, _ := itemRepo.FindByIDWithDetails(req.ItemID)
		if item != nil {
			for i := range req.StepInstances {
				if req.StepInstances[i].ID == outcome.stepInstanceID {
					s.eventCoordinator.EmitApprovalEscalated(req, &req.StepInstances[i], outcome.action, outcome.newApproverIDs, outcome.newCustomerIDs, item, actorUserID)
					break
				}
			}
			s.emitAdvanceEvents(req, item, outcome.advance, actorUserID)
		}
	}
	return nil
}

// escalateReassign swaps the approver pool to the configured escalation target.
// Returns the newly active internal users and portal customers.
func (s *ApprovalService) escalateReassign(ctx context.Context, tx database.Tx, si *models.ApprovalStepInstance, step *models.ApprovalStep, req *models.ApprovalRequest, actor *int, reason string) (userIDs, customerIDs []int, err error) {
	if step.EscalationTargetSource == "" {
		return nil, nil, fmt.Errorf("escalation_action=reassign requires escalation_target_source")
	}

	priorPool, err := s.runtimeRepo.LoadActiveApproverUserIDs(ctx, tx, si.ID)
	if err != nil {
		return nil, nil, err
	}
	priorCustomers, err := s.runtimeRepo.LoadActiveApproverCustomerIDs(ctx, tx, si.ID)
	if err != nil {
		return nil, nil, err
	}

	if err := s.runtimeRepo.DeactivateApprovers(ctx, tx, si.ID); err != nil {
		return nil, nil, err
	}

	// Resolve the escalation target as if it were the approver_source. Reuse
	// resolveApproverSource by rewriting the step into a target-shaped probe.
	probe := *step
	probe.ApproverSource = step.EscalationTargetSource
	probe.ApproverFieldIdentifier = step.EscalationTargetFieldIdentifier
	probe.ApproverFieldID = step.EscalationTargetFieldID
	probe.ApproverRoleID = step.EscalationTargetRoleID
	probe.ApproverGroupID = step.EscalationTargetGroupID
	probe.ApproverUserID = step.EscalationTargetUserID

	itemRepo := repository.NewItemRepository(s.db)
	item, err := itemRepo.FindByIDForUpdate(tx, req.ItemID)
	if err != nil {
		return nil, nil, fmt.Errorf("reload item: %w", err)
	}
	if err := s.resolveAndSnapshotApprovers(ctx, tx, si.ID, probe, item, req.TriggeredByUserID); err != nil {
		return nil, nil, fmt.Errorf("resolve escalation target: %w", err)
	}

	newPool, err := s.runtimeRepo.LoadActiveApproverUserIDs(ctx, tx, si.ID)
	if err != nil {
		return nil, nil, err
	}
	newCustomers, err := s.runtimeRepo.LoadActiveApproverCustomerIDs(ctx, tx, si.ID)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now().UTC()
	newCount := si.EscalationCount + 1
	var newDue sql.NullTime
	if step.EscalationAfterHours != nil {
		if step.MaxEscalations == nil || newCount < *step.MaxEscalations {
			newDue = sql.NullTime{Time: now.Add(time.Duration(*step.EscalationAfterHours) * time.Hour), Valid: true}
		}
	}
	if err := s.runtimeRepo.UpdateEscalationCounters(ctx, tx, si.ID, newCount, now, newDue); err != nil {
		return nil, nil, err
	}
	si.EscalationCount = newCount

	if _, err := s.runtimeRepo.WriteDecision(ctx, tx, req.ID, &si.ID, actor, nil, models.ApprovalDecisionEscalate, "", nil, map[string]any{
		"reason":               reason,
		"action":               models.ApprovalEscalationActionReassign,
		"prior_pool":           priorPool,
		"new_pool":             newPool,
		"prior_pool_customers": priorCustomers,
		"new_pool_customers":   newCustomers,
		"escalation_count":     newCount,
		"max_escalations":      step.MaxEscalations,
	}); err != nil {
		return nil, nil, err
	}
	return addedApprovers(priorPool, newPool), addedApprovers(priorCustomers, newCustomers), nil
}

func addedApprovers(previous, current []int) []int {
	var added []int
	for _, id := range current {
		if !slices.Contains(previous, id) {
			added = append(added, id)
		}
	}
	return added
}

// Delegate hands the actor's seat in the active step pool to another user.
// Mirrors the on-leave substitute flow but driven by the user.
func (s *ApprovalService) Delegate(ctx context.Context, requestID, actorUserID, toUserID int, comment string) error {
	if toUserID == 0 || toUserID == actorUserID {
		return errors.New("delegate target must be a different user")
	}

	stepInstanceID, err := database.WithTxResult(s.db, func(tx database.Tx) (int, error) {
		req, err := s.runtimeRepo.LoadRequestByIDInTx(ctx, tx, requestID)
		if err != nil {
			return 0, err
		}
		if req.Status != models.ApprovalRequestStatusPending {
			return 0, fmt.Errorf("approval request %d is not pending", requestID)
		}
		stepInstance, err := s.runtimeRepo.FindActiveStepForUser(ctx, tx, requestID, actorUserID, false)
		if err != nil {
			return 0, err
		}
		if stepInstance == nil {
			return 0, fmt.Errorf("user %d is not an active approver of request %d", actorUserID, requestID)
		}
		active, voted, allowSelf, err := s.runtimeRepo.DelegateStatus(ctx, tx, stepInstance.ID, toUserID)
		if err != nil {
			return 0, err
		}
		if !allowSelf && toUserID == req.TriggeredByUserID {
			return 0, errors.New("self-approval is not allowed for this step")
		}
		if voted {
			return 0, errors.New("delegate has already voted on this step")
		}
		if err := s.runtimeRepo.DeactivateApproverByUser(ctx, tx, stepInstance.ID, actorUserID); err != nil {
			return 0, err
		}
		if !active {
			if err := s.runtimeRepo.InsertDelegatedApprover(ctx, tx, stepInstance.ID, toUserID, actorUserID); err != nil {
				return 0, err
			}
		}
		delegated := toUserID
		if _, err := s.runtimeRepo.WriteDecision(ctx, tx, requestID, &stepInstance.ID, &actorUserID, nil,
			models.ApprovalDecisionDelegate, comment, &delegated, map[string]any{
				"from_user_id": actorUserID,
				"to_user_id":   toUserID,
			}); err != nil {
			return 0, err
		}
		if !active {
			return stepInstance.ID, nil
		}
		return 0, nil
	})
	if err != nil {
		return err
	}

	if s.eventCoordinator != nil && stepInstanceID > 0 {
		out, _ := s.GetRequest(ctx, requestID)
		if out != nil {
			item, _ := repository.NewItemRepository(s.db).FindByIDWithDetails(out.ItemID)
			if item != nil {
				for i := range out.StepInstances {
					if out.StepInstances[i].ID == stepInstanceID {
						s.eventCoordinator.NotifyNewApprovalApprovers(out, &out.StepInstances[i], []int{toUserID}, nil, item, actorUserID)
						break
					}
				}
			}
		}
	}
	return nil
}

// RefreshApprovers re-resolves the configured approver_source for a pending
// step instance, applies on-leave handling, and replaces the snapshot. Admin
// path — useful when a source field was edited mid-flow and the admin wants
// the change to take effect.
func (s *ApprovalService) RefreshApprovers(ctx context.Context, stepInstanceID, actorUserID int, comment string) error {
	type refreshOutcome struct {
		advance         approvalAdvance
		stepInstanceID  int
		newPool         []int
		newCustomerPool []int
		requestID       int
	}

	outcome, err := database.WithTxResult(s.db, func(tx database.Tx) (refreshOutcome, error) {
		var out refreshOutcome
		req, si, err := s.lockStep(ctx, tx, stepInstanceID)
		if errors.Is(err, repository.ErrNotFound) {
			return out, errors.New("step instance not found")
		}
		if err != nil {
			return out, err
		}
		if req.Status != models.ApprovalRequestStatusPending || si.Status != models.ApprovalStepStatusPending || si.StartedAt == nil {
			return out, errors.New("step instance is not pending")
		}

		step, err := s.templateRepo.FindStepByIDInTx(ctx, tx, si.ApprovalStepID)
		if err != nil {
			return out, err
		}

		priorPool, err := s.runtimeRepo.LoadActiveApproverUserIDs(ctx, tx, si.ID)
		if err != nil {
			return out, err
		}
		priorCustomers, err := s.runtimeRepo.LoadActiveApproverCustomerIDs(ctx, tx, si.ID)
		if err != nil {
			return out, err
		}

		if err := s.runtimeRepo.DeactivateApprovers(ctx, tx, si.ID); err != nil {
			return out, err
		}

		items := repository.NewItemRepository(s.db)
		item, err := items.FindByIDForUpdate(tx, req.ItemID)
		if err != nil {
			return out, err
		}
		if err := s.resolveAndSnapshotApprovers(ctx, tx, si.ID, *step, item, req.TriggeredByUserID); err != nil {
			return out, err
		}

		newPool, err := s.runtimeRepo.LoadActiveApproverUserIDs(ctx, tx, si.ID)
		if err != nil {
			return out, err
		}
		newCustomerPool, err := s.runtimeRepo.LoadActiveApproverCustomerIDs(ctx, tx, si.ID)
		if err != nil {
			return out, err
		}

		actor := &actorUserID
		if actorUserID == 0 {
			actor = nil
		}
		if _, err := s.runtimeRepo.WriteDecision(ctx, tx, req.ID, &si.ID, actor, nil, models.ApprovalDecisionReassign, comment, nil, map[string]any{
			"reason":             "refresh_approvers",
			"prior_pool":         priorPool,
			"new_pool":           newPool,
			"new_pool_customers": newCustomerPool,
		}); err != nil {
			return out, err
		}
		out.stepInstanceID = si.ID
		out.newPool = addedApprovers(priorPool, newPool)
		out.newCustomerPool = addedApprovers(priorCustomers, newCustomerPool)
		out.requestID = req.ID
		out.advance, err = s.advanceForVotes(ctx, tx, req, si, step, approvalActor{}, items)
		return out, err
	})
	if err != nil {
		return err
	}

	s.publishAdvance(ctx, outcome.advance)
	if s.eventCoordinator != nil {
		req, _ := s.GetRequest(ctx, outcome.requestID)
		if req == nil {
			return nil
		}
		itm, _ := repository.NewItemRepository(s.db).FindByIDWithDetails(req.ItemID)
		if itm != nil {
			for i := range req.StepInstances {
				if req.StepInstances[i].ID == outcome.stepInstanceID && req.StepInstances[i].Status == models.ApprovalStepStatusPending {
					s.eventCoordinator.NotifyNewApprovalApprovers(req, &req.StepInstances[i], outcome.newPool, outcome.newCustomerPool, itm, actorUserID)
					break
				}
			}
			s.emitAdvanceEvents(req, itm, outcome.advance, actorUserID)
		}
	}
	return nil
}

// ----------------------------------------------------------------------------
// Gating helpers used by WorkflowService.PerformTransition
// ----------------------------------------------------------------------------
