function hasRequirementsAccess(workspaceId, viewSettingsStore, workspacePermissions) {
  return (
    viewSettingsStore.requirementsEnabled(workspaceId) &&
    (workspacePermissions.isSystemAdmin ||
      workspacePermissions.hasPermission(workspaceId, 'page.view') ||
      workspacePermissions.hasPermission(workspaceId, 'page.admin') ||
      workspacePermissions.hasPermission(workspaceId, 'workspace.admin'))
  );
}

export function mobileRequirementWorkspaces(
  regularWorkspaces,
  viewSettingsStore,
  workspacePermissions
) {
  return (regularWorkspaces ?? []).filter((workspace) =>
    hasRequirementsAccess(workspace.id, viewSettingsStore, workspacePermissions)
  );
}

export function canOpenMobileRequirements(
  view,
  workspaceId,
  regularWorkspaces,
  viewSettingsStore,
  workspacePermissions
) {
  if (view === 'mobile-requirement-detail') {
    return hasRequirementsAccess(workspaceId, viewSettingsStore, workspacePermissions);
  }
  return (
    mobileRequirementWorkspaces(regularWorkspaces, viewSettingsStore, workspacePermissions).length >
    0
  );
}

export function canCreateMobileWorkItem(
  regularWorkspaces,
  workspacePermissions,
  personalWorkspaceId = null
) {
  if (typeof workspacePermissions.canCreateAnywhere === 'function') {
    return workspacePermissions.canCreateAnywhere({
      workspaces: regularWorkspaces,
      excludeWorkspaceIds: [personalWorkspaceId],
    });
  }
  return (regularWorkspaces ?? []).some((workspace) =>
    workspacePermissions.canCreate(workspace.id)
  );
}

export function mobileCreateFabVisible(
  view,
  isTabView,
  regularWorkspaces,
  workspacePermissions,
  personalWorkspaceId = null
) {
  return (
    isTabView &&
    (view === 'mobile-personal' ||
      canCreateMobileWorkItem(regularWorkspaces, workspacePermissions, personalWorkspaceId))
  );
}
