<script>
  import { dropTargetForElements } from '@atlaskit/pragmatic-drag-and-drop/element/adapter';
  import ChevronRight from '@tabler/icons-svelte-runes/icons/chevron-right';
  import Dots from '@tabler/icons-svelte-runes/icons/dots';
  import Edit from '@tabler/icons-svelte-runes/icons/edit';
  import Folder from '@tabler/icons-svelte-runes/icons/folder';
  import ListCheck from '@tabler/icons-svelte-runes/icons/list-check';
  import Plus from '@tabler/icons-svelte-runes/icons/plus';
  import Trash from '@tabler/icons-svelte-runes/icons/trash';
  import Button from '../../components/Button.svelte';
  import DropdownMenu from '../../layout/DropdownMenu.svelte';
  import { t } from '../../stores/i18n.svelte.js';
  import { getShortcutDisplay, toHotkeyString } from '../../utils/keyboardShortcuts.js';
  import { flattenFolderTree } from './testFolderTree.js';

  let {
    workspaceId, tree, selectedFolder, allCount, canManage, dialogOpen,
    oncreate, onedit, ondelete, onmove, onselect
  } = $props();

  let collapsed = $state(new Set());
  let dropTarget = $state(null);
  const rows = $derived(flattenFolderTree(tree, collapsed));

  function toggle(id) {
    const next = new Set(collapsed);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    collapsed = next;
  }

  function folderTarget(element, folderId) {
    return {
      destroy: dropTargetForElements({
        element,
        canDrop: ({ source: { data } }) => canManage && data.type === 'test-case' &&
          data.workspaceId === workspaceId && data.folderId !== folderId,
        onDragEnter: () => dropTarget = folderId,
        onDragLeave: () => dropTarget = null,
        onDrop: ({ source }) => {
          dropTarget = null;
          onmove(source.data.id, folderId);
        }
      })
    };
  }
</script>

<section class="mx-4 mt-4 pt-3 border-t border-ds-border" data-testid="test-case-folders">
  <div class="mb-2 flex items-center justify-between gap-1">
    <h2 class="text-xs font-medium uppercase tracking-wide text-ds-text-subtle">{t('testing.folders')}</h2>
    {#if canManage}
      <Button
        variant="ghost" size="small" icon={Plus} title={t('testing.addFolder')}
        ariaLabel={t('testing.addFolder')} dataTestid="test-folder-create"
        keyboardHint={getShortcutDisplay('testCases', 'addFolder')}
        hotkeyConfig={{ key: toHotkeyString('testCases', 'addFolder'), guard: () => !dialogOpen }}
        onclick={oncreate}
      />
    {/if}
  </div>
  <div class="space-y-1 text-sm">
    <button
      type="button" class="folder-row w-full ps-6 pe-2" class:active={selectedFolder === null}
      aria-current={selectedFolder === null ? 'page' : undefined}
      data-testid="test-folder-all" onclick={() => onselect(null)}
    >
      <ListCheck size={16} class="shrink-0" data-testid="test-folder-all-icon" />
      <span class="flex-1 truncate text-start">{t('testing.allTests')}</span>
      <span class="text-xs tabular-nums" data-testid="test-folder-all-count">{allCount ?? '—'}</span>
    </button>
    {#each rows as { node, depth } (node.id)}
      <div
        class="folder-row" class:active={selectedFolder === node.id} class:drop-target={dropTarget === node.id}
        style:padding-inline-start={`${depth * 16}px`} use:folderTarget={node.id}
      >
        {#if node.children.length}
          <button
            type="button" class="grid w-6 h-7 shrink-0 place-items-center rounded hover:bg-ds-background-neutral-hovered"
            aria-label={collapsed.has(node.id) ? t('testing.expandFolder') : t('testing.collapseFolder')}
            aria-expanded={!collapsed.has(node.id)} data-testid={`test-folder-${node.id}-toggle`}
            onclick={() => toggle(node.id)}
          >
            <ChevronRight size={15} class={collapsed.has(node.id) ? 'rtl:rotate-180' : 'rotate-90'} />
          </button>
        {:else}
          <span class="w-6 shrink-0"></span>
        {/if}
        <button
          type="button" class="flex min-w-0 flex-1 items-center gap-2 py-2 pe-2 text-start"
          aria-current={selectedFolder === node.id ? 'page' : undefined}
          data-testid={`test-folder-${node.id}`} title={node.name} onclick={() => onselect(node.id)}
        >
          <Folder size={16} class="shrink-0" data-testid={`test-folder-${node.id}-icon`} />
          <span class="flex-1 truncate">{node.name}</span>
          <span class="text-xs tabular-nums" data-testid={`test-folder-${node.id}-count`}>{node.test_case_count ?? 0}</span>
        </button>
        {#if canManage && selectedFolder === node.id}
          <DropdownMenu
            triggerIcon={Dots} showChevron={false} iconOnly
            triggerLabel={node.name} triggerTestid={`test-folder-${node.id}-actions`}
            triggerClass="p-1 me-1" placement="bottom-end"
            items={[
              { id: 'edit', icon: Edit, title: t('testing.editFolder'), onClick: () => onedit(node) },
              { id: 'delete', icon: Trash, title: t('testing.deleteFolder'), color: 'var(--ds-text-danger)', onClick: () => ondelete(node.id) }
            ]}
          />
        {/if}
      </div>
    {/each}
  </div>
</section>

<style>
  .folder-row {
    display: flex;
    align-items: center;
    border-radius: 0.5rem;
    color: var(--ds-text-subtle);
  }
  button.folder-row {
    gap: 0.5rem;
    padding-block: 0.5rem;
  }
  .folder-row:hover {
    background: var(--ds-background-neutral-hovered);
    color: var(--ds-text);
  }
  .folder-row.active {
    background: color-mix(in srgb, var(--ds-interactive) 12%, transparent);
    color: var(--ds-text);
    font-weight: var(--ds-weight-medium);
  }
  .folder-row.drop-target {
    background: var(--ds-interactive-subtle);
    outline: 1px solid var(--ds-interactive);
  }
</style>
