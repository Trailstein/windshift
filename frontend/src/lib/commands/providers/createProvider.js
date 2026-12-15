import { workspacePermissions } from '../../stores/workspacePermissions.svelte.js';
import { BUCKET } from '../buckets.js';
import { createCommand } from '../types.js';

function dispatchCreateModal(type, workspaceId) {
  window.dispatchEvent(
    new CustomEvent('show-create-modal', {
      detail: {
        type,
        workspaceId: workspaceId ? Number(workspaceId) : undefined,
      },
    })
  );
}

/**
 * Global "Create X" actions. When inside a workspace, the create modal
 * auto-selects the current workspace (existing behavior preserved).
 */
export function createProvider(ctx) {
  const { t, workspaceId } = ctx;
  const allowed = (permission) =>
    ctx.isSystemAdmin || ctx.permissions?.userPermissionKeys?.has(permission);
  const canCreateMilestone =
    (workspaceId && workspacePermissions.canEdit(workspaceId)) || allowed('milestone.create');
  const regularWorkspaces = [
    ...(ctx.workspace && !ctx.workspace.is_personal ? [ctx.workspace] : []),
    ...(ctx.workspaces || []).filter((workspace) => workspace && !workspace.is_personal),
  ];
  const personalWorkspaceIds = [
    ...(ctx.workspace?.is_personal ? [ctx.workspace.id] : []),
    ...(ctx.workspaces || [])
      .filter((workspace) => workspace?.is_personal)
      .map((workspace) => workspace.id),
  ];
  const canCreateWorkItem =
    typeof workspacePermissions.canCreateAnywhere === 'function'
      ? workspacePermissions.canCreateAnywhere({
          workspaces: regularWorkspaces,
          excludeWorkspaceIds: personalWorkspaceIds,
        })
      : regularWorkspaces.some((workspace) => workspacePermissions.canCreate?.(workspace.id));

  const make = (id, createType, labelKey, descriptionKey, keywords) =>
    createCommand({
      id,
      label: t(labelKey),
      description: t(descriptionKey),
      bucket: BUCKET.CREATE,
      keywords,
      execute: () => dispatchCreateModal(createType, workspaceId),
    });

  return [
    canCreateWorkItem &&
      make(
        'create-work-item',
        'work-item',
        'commandPalette.commands.createWorkItem.label',
        'commandPalette.commands.createWorkItem.description',
        ['create', 'new', 'work', 'item', 'task', 'issue']
      ),
    allowed('workspace.create') &&
      make(
        'create-workspace',
        'workspace',
        'commandPalette.commands.createWorkspace.label',
        'commandPalette.commands.createWorkspace.description',
        ['create', 'new', 'workspace', 'project', 'space']
      ),
    canCreateMilestone &&
      make(
        'create-milestone',
        'milestone',
        'commandPalette.commands.createMilestone.label',
        'commandPalette.commands.createMilestone.description',
        ['create', 'new', 'milestone', 'target', 'deadline']
      ),
    make(
      'create-collection',
      'collection',
      'commandPalette.commands.createCollection.label',
      'commandPalette.commands.createCollection.description',
      ['create', 'new', 'collection', 'group']
    ),
  ].filter(Boolean);
}
