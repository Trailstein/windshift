<script>
  import BasePicker from './BasePicker.svelte';
  import { onDestroy, onMount } from 'svelte';
  import Button from '../components/Button.svelte';
  import { workspacesStore } from '../stores/workspaces.svelte.js';
  import Briefcase from '@lucide/svelte/icons/briefcase';
  import { workspaceIconMap } from '../utils/icons.js';
  import { t } from '../stores/i18n.svelte.js';

  let {
    value = $bindable([]),
    placeholder = '',
    label = '',
    id = undefined,
    disabled = false,
    multiple = true,
    allowClear = false,
    items = null,
    filterWorkspace = null,
    trigger = null,
    triggerTestid = undefined,
    searchTestid = undefined,
    menuTestid = undefined,
    scrollTestid = undefined,
    optionContent = null,
    ariaLabel = undefined,
    optionTestid = null,
    class: className = '',
    onChange = () => {},
    onSelect = () => {},
    onCancel = () => {}
  } = $props();

  const resolvedPlaceholder = $derived(placeholder || t('pickers.selectWorkspaces'));

  let loadedWorkspaces = $state([]);
  let search = $state(null);
  // Server results replace the cached page while a search is active; before
  // the first response (and once the query clears) the cached page applies
  // with instant local filtering.
  const candidates = $derived(items ?? search?.workspaces ?? loadedWorkspaces);
  const workspaces = $derived(filterWorkspace ? candidates.filter(filterWorkspace) : candidates);
  let loading = $state(false);
  let error = $state(null);

  // Every workspace we have ever seen, so a selected chip stays resolvable
  // after the option list is replaced by a server search and then cleared.
  let knownById = $state(new Map());

  function rememberWorkspaces(list) {
    if (!list || list.length === 0) return;
    const next = new Map(knownById);
    let changed = false;
    for (const w of list) {
      if (!w || w.id == null || next.has(w.id)) continue;
      next.set(w.id, w);
      changed = true;
    }
    if (changed) knownById = next;
  }

  function resolveMissingWorkspaceLabel(id) {
    const ws = items?.find((workspace) => workspace.id === id) ?? knownById.get(id);
    if (ws) return ws.name || ws.key || `#${id}`;
    return `#${id}`;
  }

  onMount(async () => {
    if (items === null) {
      await loadWorkspaces();
    }
  });

  async function loadWorkspaces() {
    if (loading) return;

    try {
      loading = true;
      error = null;
      const allWorkspaces = (await workspacesStore.load()) || [];
      // Filter out personal workspaces for dropdown
      loadedWorkspaces = allWorkspaces.filter(w => !w.is_personal);
      rememberWorkspaces(loadedWorkspaces);
    } catch (err) {
      console.error('Failed to load workspaces:', err);
      error = err.message || 'Failed to load workspaces';
      loadedWorkspaces = [];
    } finally {
      loading = false;
    }
  }

  function getIconComponent(iconName) {
    if (iconName && workspaceIconMap[iconName]) {
      return workspaceIconMap[iconName];
    }
    return Briefcase;
  }

  const searchPageSize = 100;
  let searchController;
  const hasPages = $derived(search?.total > searchPageSize);
  onDestroy(() => searchController?.abort());

  async function handleSearchChange(query, page = 1) {
    searchController?.abort();
    const trimmed = query.trim();
    if (!trimmed) {
      search = null;
      return;
    }
    searchController = new AbortController();
    const { signal } = searchController;
    const result = await workspacesStore.searchWorkspaces(trimmed, { page, limit: searchPageSize, signal });
    if (signal.aborted) return;
    const matches = (result.workspaces || []).filter(w => !w.is_personal);
    search = { query: trimmed, page, total: result.total, workspaces: matches };
    rememberWorkspaces(matches);
  }
</script>

{#snippet selectedTrigger()}
  {@render trigger(value == null ? resolvedPlaceholder : resolveMissingWorkspaceLabel(value))}
{/snippet}

{#snippet searchPagination()}
  <div class="flex items-center justify-between gap-2 p-2">
    <Button size="small" variant="ghost" dataTestid="workspace-search-previous"
      disabled={search.page === 1} onclick={() => handleSearchChange(search.query, search.page - 1)}>
      {t('common.previous')}
    </Button>
    <span class="text-sm text-ds-text-subtle">{search.page} / {Math.ceil(search.total / searchPageSize)}</span>
    <Button size="small" variant="ghost" dataTestid="workspace-search-next"
      disabled={search.page * searchPageSize >= search.total} onclick={() => handleSearchChange(search.query, search.page + 1)}>
      {t('common.next')}
    </Button>
  </div>
{/snippet}

<BasePicker
  bind:value
  items={workspaces}
  {loading}
  {error}
  {id}
  {ariaLabel}
  {triggerTestid}
  {searchTestid}
  {menuTestid}
  {scrollTestid}
  searchPlaceholder={t('pickers.searchWorkspaces')}
  children={trigger ? selectedTrigger : null}
  itemSnippet={optionContent ?? workspaceRow}
  footer={hasPages ? searchPagination : null}
  keepOpenOnFooterTab={hasPages}
  {optionTestid}
  placeholder={resolvedPlaceholder}
  {label}
  {disabled}
  class={className}
  multiple={multiple}
  {allowClear}
  serverSearch={search !== null}
  resolveMissingLabel={resolveMissingWorkspaceLabel}
  onSearchChange={items === null ? handleSearchChange : null}
  onOpen={() => { if (trigger) handleSearchChange(''); }}
  searchFields={['name', 'key', 'description']}
  getValue={(workspace) => workspace?.id}
  getLabel={(workspace) => workspace?.name ?? ''}
  onChange={(value) => onChange(value)}
  onSelect={(item) => onSelect(item)}
  onCancel={() => onCancel()}
>
  {#snippet chipSnippet({ item: workspace })}
    <!-- Workspace Icon/Avatar -->
    <div class="w-3.5 h-3.5 rounded flex items-center justify-center text-white flex-shrink-0 overflow-hidden"
         style="background-color: {workspace.color || '#3b82f6'};">
      {#if workspace.avatar || workspace.image}
        <img src={workspace.avatar || workspace.image} alt="" class="w-full h-full object-cover" />
      {:else}
        {@const WsIcon = getIconComponent(workspace.icon)}
        <WsIcon class="w-2 h-2" />
      {/if}
    </div>
    <span>{workspace.key ?? workspace.label ?? workspace.name ?? ''}</span>
  {/snippet}

</BasePicker>

{#snippet workspaceRow({ item: workspace })}
    <div class="flex items-center gap-3 flex-1 min-w-0">
      <!-- Workspace Icon/Avatar -->
      <div class="flex-shrink-0">
        <div class="w-6 h-6 rounded-md flex items-center justify-center text-white text-xs overflow-hidden"
             style="background-color: {workspace.color || '#3b82f6'};">
          {#if workspace.avatar || workspace.image}
            <img src={workspace.avatar || workspace.image} alt="" class="w-full h-full object-cover" />
          {:else}
            {@const WsIcon = getIconComponent(workspace.icon)}
            <WsIcon class="w-3 h-3" />
          {/if}
        </div>
      </div>

      <!-- Workspace Info -->
      <div class="flex flex-col min-w-0">
        <div class="flex items-center gap-2">
          <span class="text-xs px-1.5 py-0.5 rounded"
                style="background-color: var(--ds-surface); color: var(--ds-text-subtle);">
            {workspace.key}
          </span>
          <span class="truncate">{workspace.name}</span>
        </div>
        {#if workspace.description}
          <span class="text-sm truncate" style="color: var(--ds-text-subtle);">{workspace.description}</span>
        {/if}
      </div>
    </div>
{/snippet}
