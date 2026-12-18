<script>
  import { labels } from '../../api/misc.js';
  import Chip from '../../components/Chip.svelte';
  import WorkspaceLabelCombobox from '../../pickers/WorkspaceLabelCombobox.svelte';
  import { t } from '../../stores/i18n.svelte.js';

  let { item, canEdit, onitemUpdated, onupdateError } = $props();
  let saving = $state(false);
  let names = $derived((item.labels ?? []).map((label) => label.name));

  async function save(result) {
    if (saving || !canEdit) return;
    const id = item.id;
    saving = true;
    try {
      const updated = await labels.setForItem(id, result.labels.map((label) => label.id));
      if (item.id === id) {
        onitemUpdated?.({ item: { ...item, labels: updated }, field: 'labels', value: updated });
      }
    } catch (error) {
      onupdateError?.({ error: error.message, field: 'labels' });
    } finally {
      saving = false;
    }
  }
</script>

{#snippet chips()}
  <span class="flex min-w-0 flex-wrap items-center gap-1 text-sm text-ds-text-subtle" title={names.join(', ')}>
    {#each (item.labels ?? []).slice(0, 3) as label (label.id)}
      <Chip appearance="metadata" dotColor={label.color}>
        <span class="block truncate" dir="auto">{label.name}</span>
      </Chip>
    {:else}
      {canEdit ? t('items.addLabel') : t('common.none')}
    {/each}
    {#if names.length > 3}
      <Chip appearance="metadata">+{names.length - 3}</Chip>
    {/if}
  </span>
{/snippet}

{#if canEdit}
  <WorkspaceLabelCombobox
    workspaceId={item.workspace_id}
    value={names}
    testidPrefix={`list-cell-labels-${item.id}`}
    loading={saving}
    class="cursor-pointer"
    onSelect={save}
  >
    {@render chips()}
  </WorkspaceLabelCombobox>
{:else}
  {@render chips()}
{/if}
