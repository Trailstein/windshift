import { getAbortSignal } from 'svelte';
import { fromStore } from 'svelte/store';
import { t } from '../stores/i18n.svelte.js';
import { workspacesStore } from '../stores/workspaces.svelte.js';
import { workspaceMenuItems } from './workspaceMenu.js';

export function useWorkspaceMenu(getRecentIds = () => []) {
  const directory = fromStore(workspacesStore);
  let query = $state('');
  let matches = $state(null);

  function search(value) {
    query = value;
  }

  $effect(() => {
    const term = query.trim();
    matches = null;
    if (!term || !directory.current.truncated) return;
    const signal = getAbortSignal();
    const timer = setTimeout(async () => {
      const result = await workspacesStore.searchWorkspaces(term, { signal });
      if (!signal.aborted) matches = result.workspaces.filter((ws) => !ws.is_personal);
    }, 150);
    return () => clearTimeout(timer);
  });

  const items = $derived(
    workspaceMenuItems(
      matches ?? directory.current.regularWorkspaces ?? [],
      query,
      search,
      t,
      getRecentIds()
    )
  );

  return {
    get items() {
      return items;
    },
    reset() {
      query = '';
    },
  };
}
