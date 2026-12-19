<script>
  import { collections } from '../api/collections.js';
  import { fragmentViews, fragmentLinks } from '../navigation/fragmentNavigation.js';
  import { currentWorkspace } from '../stores/workspaces.svelte.js';
  import { moduleSettings } from '../stores/moduleSettings.js';
  import { viewSettingsStore } from '../stores/viewSettings.svelte.js';
  import { workspacePermissions } from '../stores/workspacePermissions.svelte.js';
  import { ensureExtensionsLoaded } from '../stores/extensions.svelte.js';
  import FragmentFrame from '../components/FragmentFrame.svelte';
  import Spinner from '../components/Spinner.svelte';
  import UnauthorizedAccess from './UnauthorizedAccess.svelte';

  let { route } = $props();
  const point = $derived(fragmentViews[route.view]);
  const workspaceId = $derived(route.view.startsWith('workspace-') ? Number(route.params.id) : null);
  const collectionId = $derived(
    point === 'collection.view' ? Number(route.params.collectionId ?? route.params.id) : null
  );
  const context = $derived({ workspaceId, collectionId });
  const allowed = $derived.by(() => {
    if (point === 'global.navigation') return true;
    if (point === 'collection.view' && !(collectionId > 0)) return false;
    if (route.view === 'collection-extension') return true;
    if (!workspaceId || Number($currentWorkspace?.id) !== workspaceId || $currentWorkspace?.is_personal) {
      return false;
    }
    if (point === 'workspace.settings.tab') return workspacePermissions.canAdminWorkspace(workspaceId);
    if (point === 'testing.navigation') {
      return workspacePermissions.canViewTests(workspaceId)
        && viewSettingsStore.testsVisible(workspaceId, null, $moduleSettings);
    }
    return workspacePermissions.canView(workspaceId);
  });
  const link = $derived(allowed && fragmentLinks(point, context).find(candidate => candidate.href === route.path));
  const ready = $derived(checkAccess(allowed, workspaceId, collectionId));

  async function checkAccess(visible, workspace, id) {
    if (!visible) return false;
    await ensureExtensionsLoaded();
    if (!id) return true;
    const collection = await collections.get(id).catch(() => null);
    return Number(collection?.id) === id
      && (!workspace || !collection.workspace_id || Number(collection.workspace_id) === workspace);
  }
</script>

{#await ready}
  <Spinner />
{:then canRead}
  {#if link && canRead}
    <FragmentFrame entry={link.entry} {context} />
  {:else}
    <UnauthorizedAccess />
  {/if}
{/await}
