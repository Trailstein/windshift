<script>
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import Group from '@lucide/svelte/icons/group';
  import BasePicker from '../../pickers/BasePicker.svelte';
  import { t } from '../../stores/i18n.svelte.js';

  let {
    options = [],
    value = '',
    onchange,
  } = $props();

  const selected = $derived(options.find((option) => option.value === value));
  const items = $derived([
    { value: '', label: t('collections.noGrouping'), field: null, testId: 'list-group-by-none' },
    ...options,
  ]);
</script>

<BasePicker
  {items}
  value={selected?.value ?? ''}
  getValue={(item) => item.value}
  getLabel={(item) => item.label}
  groupBy={(item) => item.field?.field_type === 'custom' ? t('pickers.customFields') : null}
  ariaLabel={t('collections.groupBy')}
  searchPlaceholder={t('pickers.searchFields')}
  triggerTestid="list-group-selector"
  searchTestid="list-group-selector-search"
  menuTestid="list-group-selector-menu"
  optionTestid={({ item }) => item.testId}
  onSelect={(item) => onchange?.(item.field)}
>
  {#snippet children()}
    <span
      class="flex items-center gap-2 cursor-pointer rounded-lg px-3 py-1.5 text-sm text-[var(--ds-text)] bg-[var(--ctx-surface,var(--ds-background-neutral))] hover:bg-[var(--ctx-hover-bg,var(--ds-surface-hovered))] transition-colors"
      title={t('collections.groupBy')}
    >
      <Group class="w-4 h-4 shrink-0" />
      <span class="max-w-56 truncate">{selected?.label ?? t('collections.groupBy')}</span>
      <ChevronDown class="w-3 h-3 shrink-0" />
    </span>
  {/snippet}

  {#snippet itemSnippet({ item })}
    <span class="max-w-xs wrap-anywhere text-sm" dir="auto">{item.label}</span>
  {/snippet}
</BasePicker>
