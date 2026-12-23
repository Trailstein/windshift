import { onDestroy, tick, untrack } from 'svelte';
import { fromStore } from 'svelte/store';
import { useLastSettled } from '../composables/useLastSettled.svelte.js';
import { hydrateCurrentWorkspaceFromSharedData } from '../services/authenticatedShellUI.js';
import { collectionStore } from '../stores/collectionContext.svelte.js';
import { resetScopedNavigation } from '../stores/scopedNavigation.js';
import { workspaceDataStore } from '../stores/workspaceDataStore.svelte.js';
import { loadWorkspaceGradient } from '../stores/workspaceGradient.svelte.js';
import { currentWorkspace, workspacesStore } from '../stores/workspaces.svelte.js';
import {
  mainAppNavigationIdentity,
  mainAppShellIdentity,
  resolveMainAppWorkspaceContext,
} from './mainAppWorkspaceContext.js';

const collectionViews = new Set(['board', 'backlog', 'list', 'tree', 'map', 'roadmap']);
const componentLoadedViews = new Set(['workspace-backlog', 'collection-backlog']);

export function useMainAppWorkspaceContext(getRoute, getPersonalWorkspaceId) {
  const identity = $derived(mainAppNavigationIdentity(getRoute(), getPersonalWorkspaceId()));
  const shellIdentity = $derived(mainAppShellIdentity(getRoute(), getPersonalWorkspaceId()));
  const loadedWorkspace = fromStore(currentWorkspace);
  let activeIdentity = $state(null);
  let activeShellIdentity = $state(null);
  let refreshing = $state(false);
  const shellWorkspace = useLastSettled(
    () => loadedWorkspace.current,
    () => !refreshing || loadedWorkspace.current !== null
  );
  let ready = $state(false);
  let generation = $state(0);
  let request = 0;

  // Remove outgoing content first so save-on-leave handlers still see its state.
  $effect.pre(() => {
    const key = identity;
    const shellKey = untrack(() => shellIdentity);
    const route = untrack(getRoute);
    const context = untrack(() => resolveMainAppWorkspaceContext(route, getPersonalWorkspaceId()));
    const token = ++request;
    untrack(() => {
      ready = false;
      generation += 1;
      void activate();
    });

    async function activate() {
      await tick();
      if (token !== request) return;
      const keepShell = shellKey === activeShellIdentity;
      refreshing = keepShell;
      if (!keepShell) activeShellIdentity = null;
      resetScopedNavigation({ keepWorkspaceGradient: keepShell });
      if (context.kind === 'workspace') {
        const hydrated = await hydrateCurrentWorkspaceFromSharedData(context.workspaceId);
        if (token !== request) return;
        if (!hydrated) refreshing = false;
        await loadWorkspaceGradient(context.workspaceId);
      } else if (context.kind === 'personal-pending') {
        void workspacesStore.loadPersonalWorkspace();
      } else if (context.kind === 'global-collection') {
        await workspaceDataStore.initializeGlobal();
      }
      if (token !== request) return;
      const view = route.view;
      // Backlog waits for the component's iteration preferences so its first
      // request can use the final server-side partition instead of loading and
      // discarding an unscoped page first.
      if (collectionViews.has(view?.split('-').at(-1)) && !componentLoadedViews.has(view)) {
        if (context.kind === 'workspace') {
          void collectionStore.load(context.workspaceId, route.params?.collectionId ?? null, view);
        } else if (context.kind === 'global-collection') {
          void collectionStore.load(null, route.params.id, view);
        }
      }
      activeIdentity = key;
      activeShellIdentity = shellKey;
      refreshing = false;
      ready = true;
    }
  });

  onDestroy(() => {
    request += 1;
    resetScopedNavigation();
  });

  return {
    get ready() {
      return ready && activeIdentity === identity;
    },
    get shellReady() {
      return activeShellIdentity === shellIdentity;
    },
    get shellWorkspace() {
      return shellWorkspace.current;
    },
    get generation() {
      return generation;
    },
  };
}
