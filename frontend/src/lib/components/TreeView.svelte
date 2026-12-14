<script>
  import ChevronDown from '@tabler/icons-svelte-runes/icons/chevron-down';
  import ChevronRight from '@tabler/icons-svelte-runes/icons/chevron-right';
  import Tooltip from './Tooltip.svelte';

  /**
   * Shared tree surface.
   *
   * Renders the structural parts every tree in the app needs — the `<ul>`,
   * per-node indentation, the expand/collapse chevron, and the drop
   * affordances — while the caller supplies the row content and actions as
   * snippets. `nodes` is a flat list in display order; each node carries a
   * `depth` and `hasChildren`. The caller owns selection, expansion, and any
   * drag-and-drop action via the props below.
   *
   * @typedef {Object} TreeContext
   * @property {any} node
   * @property {any} key
   * @property {number} depth
   * @property {boolean} hasChildren
   * @property {boolean} expanded
   * @property {boolean} active
   */
  let {
    nodes = [],
    keyField = 'id',
    expandedIds = new Set(),
    selectedId = null,
    baseIndent = 1,
    indentStep = 0.75,
    testId = 'tree',
    ariaLabel = undefined,
    rowTestid = null,
    rowClass = null,
    rowAttrs = null,
    rowAction = null,
    rowActionParams = null,
    toggleLabel = null,
    toggleTooltip = null,
    toggleTestid = 'tree-toggle',
    onToggle = () => {},
    onSelect = () => {},
    content,
    actions = null,
  } = $props();

  const noopAction = () => {};
  const action = $derived(rowAction ?? noopAction);

  function context(node) {
    const key = node[keyField];
    return {
      node,
      key,
      depth: node.depth ?? 0,
      hasChildren: node.hasChildren ?? false,
      expanded: expandedIds.has(key),
      active: selectedId != null && key === selectedId,
    };
  }
</script>

<ul class="tree" data-testid={testId} aria-label={ariaLabel}>
  {#each nodes as node (node[keyField])}
    {@const ctx = context(node)}
    <li
      class="tree-item {rowClass ? rowClass(ctx) : ''}"
      style="padding-left: {baseIndent + ctx.depth * indentStep}rem"
      use:action={rowActionParams ? rowActionParams(ctx) : ctx.key}
      {...rowAttrs ? rowAttrs(ctx) : {}}
      data-testid={rowTestid ? rowTestid(ctx) : undefined}
    >
      {#if ctx.hasChildren}
        {#snippet chevron()}
          <button
            type="button"
            class="chevron"
            onclick={(event) => {
              event.stopPropagation();
              onToggle(ctx);
            }}
            aria-expanded={ctx.expanded}
            aria-label={toggleLabel ? toggleLabel(ctx) : undefined}
            data-testid={toggleTestid}
          >
            {#if ctx.expanded}
              <ChevronDown size={14} />
            {:else}
              <ChevronRight size={14} />
            {/if}
          </button>
        {/snippet}
        {#if toggleTooltip}
          <Tooltip content={toggleTooltip(ctx)} placement="bottom" class="inline-flex">
            {@render chevron()}
          </Tooltip>
        {:else}
          {@render chevron()}
        {/if}
      {:else}
        <span class="chevron chevron--placeholder" aria-hidden="true"></span>
      {/if}

      {#if content}
        <div class="tree-item__content">
          {@render content(ctx)}
        </div>
      {/if}

      {#if actions}
        {@render actions(ctx)}
      {/if}
    </li>
  {/each}
</ul>

<style>
  .tree {
    list-style: none;
    padding: 0.5rem 0;
    margin: 0;
  }

  .tree-item {
    position: relative;
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding-right: 0.5rem;
    transition: background-color var(--duration-fast, 100ms) ease;
  }

  .tree-item__content {
    flex: 1;
    min-width: 0;
    display: flex;
  }

  .chevron {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 1.125rem;
    height: 1.125rem;
    flex-shrink: 0;
    border: none;
    background: transparent;
    color: var(--ds-text-subtle);
    border-radius: 0.25rem;
    cursor: pointer;
    padding: 0;
  }

  .chevron:hover {
    background: var(--ds-background-neutral-hovered);
    color: var(--ds-text);
  }

  /* Empty slot keeps title text aligned with rows that DO have a chevron,
     so leaf and branch rows share a left edge. */
  .chevron--placeholder {
    cursor: default;
  }

  .chevron--placeholder::before {
    content: '';
    width: 0.25rem;
    height: 0.25rem;
    border: 1px solid currentColor;
    border-radius: 9999px;
    opacity: 0.7;
  }

  .chevron--placeholder:hover {
    background: transparent;
    color: var(--ds-text-subtle);
  }

  /* Drop affordances: a thin line for sibling drops, full-row tint for child drops. */
  .tree-item.drop-top::before,
  .tree-item.drop-bottom::after {
    content: '';
    position: absolute;
    left: 0.25rem;
    right: 0.25rem;
    height: 2px;
    background: var(--ds-border-focused, #3b82f6);
    pointer-events: none;
  }

  .tree-item.drop-top::before {
    top: -1px;
  }

  .tree-item.drop-bottom::after {
    bottom: -1px;
  }

  .tree-item.drop-on {
    background: color-mix(in srgb, var(--ds-border-focused, #3b82f6) 12%, transparent);
  }
</style>
