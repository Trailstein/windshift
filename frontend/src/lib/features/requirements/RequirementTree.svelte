<script>
  import IconArrowsMoveVertical from '@tabler/icons-svelte-runes/icons/arrows-move-vertical';
  import Lozenge from '../../components/Lozenge.svelte';
  import StateDisplay from '../../components/StateDisplay.svelte';
  import TreeView from '../../components/TreeView.svelte';
  import { t } from '../../stores/i18n.svelte.js';
  import { requirementStatusLozenge } from './requirementStatuses.js';

  /** Requirement hierarchy rendered from the unpaginated registry rows. */
  let {
    rows = [],
    loading = false,
    canEdit = false,
    onSelect = () => {},
    onMove = () => {},
  } = $props();

  let collapsed = $state(new Set());

  // Build the requirement forest. A requirement is a root when its backing
  // page has no parent, or the parent is not itself a visible requirement
  // (for example a wiki page, or a page the caller cannot see).
  const tree = $derived.by(() => {
    const byPageId = new Map(rows.map((row) => [row.page_id, row]));
    const childrenByParent = new Map();
    const roots = [];
    for (const row of rows) {
      const parentId = row.parent_id;
      if (parentId != null && parentId !== row.page_id && byPageId.has(parentId)) {
        const siblings = childrenByParent.get(parentId) ?? [];
        siblings.push(row);
        childrenByParent.set(parentId, siblings);
      } else {
        roots.push(row);
      }
    }
    const byNumber = (a, b) => a.requirement_number - b.requirement_number;
    roots.sort(byNumber);
    for (const siblings of childrenByParent.values()) siblings.sort(byNumber);
    return { childrenByParent, roots };
  });

  // Flatten to the display order the shared TreeView expects, skipping the
  // children of collapsed nodes.
  const visibleNodes = $derived.by(() => {
    const out = [];
    const walk = (requirement, depth) => {
      const children = tree.childrenByParent.get(requirement.page_id) ?? [];
      out.push({
        ...requirement,
        id: requirement.page_id,
        depth,
        hasChildren: children.length > 0,
      });
      if (children.length > 0 && !collapsed.has(requirement.page_id)) {
        for (const child of children) walk(child, depth + 1);
      }
    };
    for (const root of tree.roots) walk(root, 0);
    return out;
  });

  const expandedIds = $derived(
    new Set([...tree.childrenByParent.keys()].filter((pageId) => !collapsed.has(pageId)))
  );

  function toggle(ctx) {
    const next = new Set(collapsed);
    if (next.has(ctx.key)) next.delete(ctx.key);
    else next.add(ctx.key);
    collapsed = next;
  }
</script>

{#if loading}
  <StateDisplay type="loading" message={t('requirements.loadError')} size="lg" />
{:else if visibleNodes.length === 0}
  <StateDisplay
    type="empty"
    title={t('requirements.emptyTitle')}
    description={t('requirements.emptyDescription')}
  />
{:else}
  <TreeView
    nodes={visibleNodes}
    {expandedIds}
    testId="requirement-tree"
    rowTestid={(ctx) => `requirement-tree-row`}
    rowClass={() => 'requirement-tree__row'}
    baseIndent={0.5}
    indentStep={1.25}
    toggleTestid="requirement-tree-toggle"
    onToggle={toggle}
    rowAttrs={(ctx) => ({ 'data-page-id': ctx.key })}
  >
    {#snippet content(ctx)}
      <button
        type="button"
        class="requirement-tree__main"
        data-testid="requirement-tree-open"
        onclick={() => onSelect(ctx.node)}
      >
        <Lozenge color="blue">{ctx.node.key}</Lozenge>
        <span class="requirement-tree__title">{ctx.node.page_title}</span>
        <Lozenge color={requirementStatusLozenge(ctx.node.status)}>
          {t(`requirements.status.${ctx.node.status}`)}
        </Lozenge>
      </button>
    {/snippet}
    {#snippet actions(ctx)}
      {#if canEdit}
        <button
          type="button"
          class="requirement-tree__move"
          title={t('common.move')}
          aria-label={t('common.move')}
          data-testid="requirement-tree-move"
          onclick={() => onMove(ctx.node)}
        >
          <IconArrowsMoveVertical size={14} />
        </button>
      {/if}
    {/snippet}
  </TreeView>
{/if}

<style>
  :global(.requirement-tree__row) {
    min-height: 2.25rem;
    border-bottom: 1px solid var(--ds-border);
  }
  :global(.requirement-tree__row:hover) {
    background: var(--ds-background-neutral-hovered);
  }
  .requirement-tree__main {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex: 1 1 auto;
    min-width: 0;
    border: none;
    background: transparent;
    padding: 0.25rem 0.5rem;
    text-align: left;
    cursor: pointer;
  }
  .requirement-tree__title {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--ds-text);
    font-size: 0.875rem;
  }
  .requirement-tree__move {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 1.5rem;
    height: 1.5rem;
    border: none;
    border-radius: 0.25rem;
    background: transparent;
    color: var(--ds-text-subtle);
    cursor: pointer;
  }
  .requirement-tree__move:hover {
    background: var(--ds-background-neutral);
    color: var(--ds-text);
  }
</style>
