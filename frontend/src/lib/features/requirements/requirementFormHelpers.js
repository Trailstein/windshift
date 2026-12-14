import { getRequirementStarterContent } from './requirementStarterTemplates.js';

/**
 * The permission surface the requirement guards read. Structural so tests can
 * pass a small fake instead of the full workspace-permissions store.
 * @typedef {{ isSystemAdmin?: boolean, hasPermission: (workspaceId: number, permission: string) => boolean }} RequirementPermissionChecker
 */

/** @type {string} */
export const DEFAULT_REQUIREMENT_TYPE = 'use_case';
/** @type {string} */
export const DEFAULT_REQUIREMENT_STATUS = 'draft';

export function applyStarterTemplate(type, t, types) {
  return (
    types.find((entry) => entry.id === type)?.template ?? getRequirementStarterContent(type, t)
  );
}

/** @param {string} content @param {boolean} contentTouched */
export function shouldConfirmTemplateReplace(content, contentTouched) {
  return Boolean(content?.trim() && contentTouched);
}

/** @param {RequirementPermissionChecker} workspacePermissions @param {number} workspaceId */
export function canCreateRequirement(workspacePermissions, workspaceId) {
  return (
    workspacePermissions.isSystemAdmin ||
    workspacePermissions.hasPermission(workspaceId, 'page.create') ||
    workspacePermissions.hasPermission(workspaceId, 'page.admin') ||
    workspacePermissions.hasPermission(workspaceId, 'workspace.admin')
  );
}

/** @param {RequirementPermissionChecker} workspacePermissions @param {number} workspaceId */
export function canEditRequirement(workspacePermissions, workspaceId) {
  return (
    workspacePermissions.isSystemAdmin ||
    workspacePermissions.hasPermission(workspaceId, 'page.edit') ||
    workspacePermissions.hasPermission(workspaceId, 'page.admin') ||
    workspacePermissions.hasPermission(workspaceId, 'workspace.admin')
  );
}

/**
 * @param {RequirementPermissionChecker} workspacePermissions
 * @param {Array<{ id: number }>} workspaces
 */
export function canCreateRequirementInAnyWorkspace(workspacePermissions, workspaces) {
  if (workspacePermissions.isSystemAdmin) return true;
  return workspaces.some((ws) => canCreateRequirement(workspacePermissions, ws.id));
}

/**
 * Default owner for a new requirement: the creator when they can be assigned.
 * @param {number | string | null} currentUserId
 * @param {Array<{ id: number | string }>} assignableUsers
 * @returns {number | string | null}
 */
export function defaultRequirementOwnerId(currentUserId, assignableUsers) {
  if (!currentUserId) return null;
  if (!assignableUsers?.length) return currentUserId;
  return assignableUsers.some((user) => user.id === currentUserId) ? currentUserId : null;
}

/** @param {{ first_name?: string, last_name?: string, username?: string, email?: string }} user */
export function formatRequirementOwnerLabel(user) {
  if (!user) return '';
  const name = [user.first_name, user.last_name].filter(Boolean).join(' ');
  return name || user.username || user.email || '';
}
