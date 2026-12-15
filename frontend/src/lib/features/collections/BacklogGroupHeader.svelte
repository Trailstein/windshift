<script>
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import Repeat from '@lucide/svelte/icons/repeat';
  import Chip from '../../components/Chip.svelte';
  import BacklogItemRow from './BacklogItemRow.svelte';
  import { t } from '../../stores/i18n.svelte.js';
  import { groupHeaderDragKey } from './backlogGroups.js';

  let {
    group,
    sectionId,
    collapseKey,
    collapsed = false,
    partial = false,
    isBacklogItem = false,
    iterationName = '',
    onToggleCollapse,
    sectionDndAction = () => {},
    groupDndAction = () => {},
    canDrag = false,
    virtualRow = null,
    ...rowProps
  } = $props();

  const parent = $derived(group.parent);
  const storyPoints = $derived(
    group.items.reduce((total, item) => total + (Number(item.story_points) || 0), 0)
  );
  const collapsible = $derived(group.items.length > 0);
  const showIterationBadge = $derived(
    Boolean(parent.iteration_id && iterationName) && parent.iteration_id !== sectionId
  );
  const countLabel = $derived(`${group.items.length}${partial ? '+' : ''}`);

  function virtualAttachment(node) { return virtualRow?.attach(node); }

  function toggleCollapse(event) {
    event.preventDefault();
    event.stopPropagation();
    onToggleCollapse?.(collapseKey);
  }
</script>

{#snippet chevron()}
  {#if collapsible}
    <button
      type="button"
      class="-mx-1 shrink-0 rounded p-0.5 group-subtle hover:bg-black/5 dark:hover:bg-white/10"
      aria-expanded={!collapsed}
      aria-label={collapsed ? t('common.expand') : t('common.collapse')}
      title={collapsed ? t('common.expand') : t('common.collapse')}
      data-testid={`backlog-group-toggle-${sectionId}-${group.groupId}`}
      onclick={toggleCollapse}
      onkeydown={(event) => event.stopPropagation()}
    >
      {#if collapsed}<ChevronRight class="w-4 h-4" />{:else}<ChevronDown class="w-4 h-4" />{/if}
    </button>
  {:else}
    <span class="-mx-1 shrink-0 w-5" aria-hidden="true"></span>
  {/if}
{/snippet}

{#snippet summary()}
  <div class="ml-auto flex shrink-0 items-center gap-3">
    {#if showIterationBadge}
      <Chip appearance="metadata" icon={Repeat} title={t('collections.epicAssignedIteration', { iteration: iterationName })}>
        {iterationName}
      </Chip>
    {/if}
    <span class="text-xs tabular-nums flex-shrink-0 group-subtle">
      {#if storyPoints > 0}
        {t('collections.epicGroupStoryPoints', { count: storyPoints })} ·
      {/if}
      {countLabel} {group.items.length === 1 && !partial ? t('common.item') : t('common.items')}
    </span>
  </div>
{/snippet}

<div use:virtualAttachment use:sectionDndAction={sectionId} class="pt-1"
  data-testid={`backlog-group-${sectionId}-${group.groupId}`} data-backlog-group-header>
  <BacklogItemRow {.../** @type {any} */ (rowProps)} item={parent} {sectionId} deferred={false}
    dragKey={groupHeaderDragKey(sectionId, parent.id)}
    readOnly={!isBacklogItem} showDragHandle={canDrag} growTitle={false}
    itemDndAction={groupDndAction}
    leadingExtra={chevron} trailingExtra={summary}
  />
</div>

<style>
  .group-subtle {
    color: var(--ctx-text-subtle, var(--ds-text-subtle));
  }
</style>
