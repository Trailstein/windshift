<script>
  import { search } from '../api/misc.js';
  import ItemKey from '../components/ItemKey.svelte';
  import ItemTypeIcon from '../components/ItemTypeIcon.svelte';
  import ChipPicker from '../pickers/ChipPicker.svelte';
  import { t } from '../stores/i18n.svelte.js';
  import { errorToast } from '../stores/toasts.svelte.js';
  import { canHaveChildren, childItemTypesForParent } from '../utils/hierarchy.js';

  let { store, placeholder } = $props();

  const NO_PARENT = '__none__';
  let results = $state([]);
  const parent = $derived(store.parentItem);
  const items = $derived([
    { id: NO_PARENT, title: t('createModal.noParentOption') },
    ...(parent && !results.some((item) => item.id === parent.id) ? [parent] : []),
    ...results,
  ]);

  function parentTypeOf(item) {
    return store.itemTypes.find((type) => type.id === item.item_type_id);
  }

  function searchParents(query) {
    const workspaceId = store.formData.workspace_id;
    const types = store.workspaceItemTypes;
    results = [];
    if (!workspaceId || !types.length) return;
    const browsing = query.trim().length < 2;
    const params = browsing ? { ql: 'statusCompleted = false', limit: 50 } : { query, limit: 20 };
    const controller = new AbortController();
    const { signal } = controller;
    const timer = setTimeout(async () => {
      try {
        const matches = await search.items({ ...params, workspaceIds: [workspaceId], signal });
        if (signal.aborted) return;
        results = (matches ?? [])
          .filter((item) => canHaveChildren(types, parentTypeOf(item)))
          .slice(0, browsing ? 50 : 10);
      } catch (error) {
        if (!signal.aborted) errorToast(error?.message || String(error));
      }
    }, 300);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }

  function selectParent(item) {
    if (item.id === NO_PARENT) {
      store.setParentItem(null);
      return;
    }
    const children = childItemTypesForParent(store.workspaceItemTypes, parentTypeOf(item));
    store.setParentItem(item, children, { locked: false });
  }
</script>

<ChipPicker
  value={parent?.id ?? null}
  {items}
  getValue={(item) => item.id}
  getLabel={(item) => item.id === NO_PARENT ? '' : item.title}
  {placeholder}
  searchable={true}
  dropdownWidth="min(28rem, calc(100vw - 2rem))"
  testId="create-parent-chip"
  onSearchChange={searchParents}
  onSelect={selectParent}
>
  {#snippet itemSnippet({ item })}
    {#if item.id === NO_PARENT}
      <span>{item.title}</span>
    {:else}
      {@const itemType = parentTypeOf(item)}
      {#if itemType}<ItemTypeIcon {itemType} />{/if}
      <ItemKey {item} workspace={{ key: item.workspace_key }} clickable={false} />
      <span class="text-sm truncate" title={item.title} data-testid={`create-parent-option-${item.id}`}>{item.title}</span>
    {/if}
  {/snippet}
</ChipPicker>
