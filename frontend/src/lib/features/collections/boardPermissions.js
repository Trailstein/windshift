import { authStore } from '../../stores/auth.svelte.js';
import { workspacePermissions } from '../../stores/workspacePermissions.svelte.js';
import { canConfigureListColumns } from './collectionService.js';

export function canConfigureBoard(workspaceId, collectionId, collection) {
  if (collectionId && String(collection?.id) !== String(collectionId)) return false;
  return canConfigureListColumns({
    collectionId,
    collectionOwnerId: collection?.created_by,
    currentUserId: authStore.currentUser?.id,
    canAdminWorkspace:
      !collectionId && workspaceId && workspacePermissions.canAdminWorkspace(workspaceId),
  });
}
