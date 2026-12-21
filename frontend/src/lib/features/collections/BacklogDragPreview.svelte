<script>
  import WorkItemRow from '../items/WorkItemRow.svelte';
  import { t } from '../../stores/i18n.svelte.js';

  let {
    parent = null,
    items = [],
    width = null,
    workspace = null,
    itemTypes = [],
    statuses = [],
    priorities = [],
    statusCategories = [],
    visibleFields = [],
  } = $props();

  const MAX_CHILD_CARDS = 3;
  const shown = $derived(items.slice(0, MAX_CHILD_CARDS));
  const hiddenCount = $derived(items.length - shown.length);
  const fields = $derived(new Set(visibleFields));
  const noop = () => {};
</script>

{#snippet card(item, isParent)}
  <WorkItemRow {item} {workspace} {itemTypes} {statuses} {priorities} {statusCategories}
    onclick={noop} growTitle={!isParent}
    showStatus={fields.has('status')} showPriority={fields.has('priority')}
    showParent={false} showAssignee={fields.has('assignee')}
    showDueDate={fields.has('due_date')} showMilestones={fields.has('milestone')}
  />
{/snippet}

<div class="flex flex-col gap-0.5" style:width={width ? `${width}px` : '28rem'} data-testid="backlog-drag-preview">
  {#if parent}{@render card(parent, true)}{/if}
  {#each shown as item (item.id)}
    <div class:pl-6={!!parent}>{@render card(item, false)}</div>
  {/each}
  {#if hiddenCount > 0}
    <div class:pl-6={!!parent}>
      <div class="rounded-md border border-dashed px-3 py-1.5 text-xs bg-[color:var(--ds-surface-raised)] border-[color:var(--ds-border)] text-[color:var(--ds-text-subtle)]"
        data-testid="backlog-drag-preview-more">
        {t('collections.dragPreviewMore', { count: hiddenCount })}
      </div>
    </div>
  {/if}
</div>
