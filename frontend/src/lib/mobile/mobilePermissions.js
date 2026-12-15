function hasRequirementsAccess(workspaceId, viewSettingsStore, workspacePermissions) {
  return (
    viewSettingsStore.requirementsEnabled(workspaceId) &&
    workspacePermissions.hasPermission(workspaceId, 'page.view')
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

export function canCreateMobileWorkItem(regularWorkspaces, workspacePermissions) {
  return (regularWorkspaces ?? []).some((workspace) =>
    workspacePermissions.canCreate(workspace.id)
  );
}

export function mobileCreateFabVisible(view, isTabView, regularWorkspaces, workspacePermissions) {
  return (
    isTabView &&
    (view === 'mobile-personal' || canCreateMobileWorkItem(regularWorkspaces, workspacePermissions))
  );
}
