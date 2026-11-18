<script>
  import IconChevronRight from '@tabler/icons-svelte-runes/icons/chevron-right';
  import IconArrowsMoveVertical from '@tabler/icons-svelte-runes/icons/arrows-move-vertical';
  import Lozenge from '../../components/Lozenge.svelte';
  import StateDisplay from '../../components/StateDisplay.svelte';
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

  const visibleNodes = $derived.by(() => {
    const out = [];
    const walk = (requirement, depth) => {
      const children = tree.childrenByParent.get(requirement.page_id) ?? [];
      out.push({ requirement, depth, hasChildren: children.length > 0 });
      if (children.length > 0 && !collapsed.has(requirement.page_id)) {
        for (const child of children) walk(child, depth + 1);
      }
    };
    for (const root of tree.roots) walk(root, 0);
    return out;
  });

  function toggle(pageId) {
    const next = new Set(collapsed);
    if (next.has(pageId)) next.delete(pageId);
    else next.add(pageId);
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
  <ul class="requirement-tree" data-testid="requirement-tree">
    {#each visibleNodes as node (node.requirement.page_id)}
      <li class="requirement-tree__node">
        <div
          class="requirement-tree__row"
          style="padding-left: calc(0.5rem + {node.depth} * 1.25rem)"
          data-testid="requirement-tree-row"
          data-page-id={node.requirement.page_id}
        >
          {#if node.hasChildren}
            <button
              type="button"
              class="requirement-tree__toggle"
              aria-label={collapsed.has(node.requirement.page_id)
                ? t('common.expand')
                : t('common.collapse')}
              aria-expanded={!collapsed.has(node.requirement.page_id)}
              data-testid="requirement-tree-toggle"
              onclick={() => toggle(node.requirement.page_id)}
            >
              <IconChevronRight
                size={14}
                class={collapsed.has(node.requirement.page_id) ? '' : 'is-expanded'}
              />
            </button>
          {:else}
            <span class="requirement-tree__toggle-spacer" aria-hidden="true"></span>
          {/if}

          <button
            type="button"
            class="requirement-tree__main"
            data-testid="requirement-tree-open"
            onclick={() => onSelect(node.requirement)}
          >
            <Lozenge color="blue">{node.requirement.key}</Lozenge>
            <span class="requirement-tree__title">{node.requirement.page_title}</span>
            <Lozenge color={requirementStatusLozenge(node.requirement.status)}>
              {t(`requirements.status.${node.requirement.status}`)}
            </Lozenge>
          </button>

          {#if canEdit}
            <button
              type="button"
              class="requirement-tree__move"
              title={t('common.move')}
              aria-label={t('common.move')}
              data-testid="requirement-tree-move"
              onclick={() => onMove(node.requirement)}
            >
              <IconArrowsMoveVertical size={14} />
            </button>
          {/if}
        </div>
      </li>
    {/each}
  </ul>
{/if}

<style>
  .requirement-tree {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .requirement-tree__node {
    list-style: none;
  }
  .requirement-tree__row {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    min-height: 2.25rem;
    border-bottom: 1px solid var(--ds-border);
  }
  .requirement-tree__row:hover {
    background: var(--ds-background-neutral-hovered);
  }
  .requirement-tree__toggle,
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
  .requirement-tree__toggle:hover,
  .requirement-tree__move:hover {
    background: var(--ds-background-neutral);
    color: var(--ds-text);
  }
  .requirement-tree__toggle :global(svg) {
    transition: transform 120ms ease;
  }
  .requirement-tree__toggle :global(svg.is-expanded) {
    transform: rotate(90deg);
  }
  .requirement-tree__toggle-spacer {
    display: inline-block;
    flex-shrink: 0;
    width: 1.5rem;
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
</style>
