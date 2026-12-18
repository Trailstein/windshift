<script>
  import { untrack } from 'svelte';
  import { BasePicker } from '.';
  import { t } from '../stores/i18n.svelte.js';
  import { errorToast } from '../stores/toasts.svelte.js';
  import { parseLabelValue, labelIdsForNames } from './labelComboboxUtils.js';
  import LabelCreateRow from './LabelCreateRow.svelte';
  import LabelItemRow from './LabelItemRow.svelte';

  let {
    id = undefined,
    testidPrefix = null,
    value = $bindable(/** @type {string[] | string} */ ([])),
    placeholder = '',
    class: className = '',
    disabled = false,
    labels: providedLabels = null,
    loading: providedLoading = false,
    loadKey = 'default',
    loadLabels,
    createLabel,
    onOpen = null,
    onClose = null,
    onSelect = () => {},
    onCancel = () => {},
    children = null,
  } = $props();

  const resolvedPlaceholder = $derived(placeholder || t('pickers.selectLabels'));
  let loadedLabels = $state([]);
  let createdLabels = $state([]);
  let internalLoading = $state(false);
  let error = $state(null);
  let loadToken = 0;
  const pendingCreates = new Map();

  const labels = $derived([...(providedLabels ?? loadedLabels), ...createdLabels]);
  const hasProvidedLabels = $derived(providedLabels !== null);
  let opened = $state(false);
  const loading = $derived(providedLoading || (!hasProvidedLabels && internalLoading));
  const valueAsNames = $derived.by(() => parseLabelValue(value));
  const valueAsIds = $derived.by(() => labelIdsForNames(valueAsNames, labels));

  $effect(() => {
    loadKey;
    if (!hasProvidedLabels && loadLabels && (!children || opened)) untrack(() => void refreshLabels(loadToken));
    return () => {
      loadToken++;
      pendingCreates.clear();
      createdLabels = [];
    };
  });

  async function refreshLabels(token) {
    internalLoading = true;
    error = null;
    try {
      const response = await loadLabels();
      if (token === loadToken) loadedLabels = response || [];
    } catch (loadError) {
      if (token !== loadToken) return;
      console.error('Failed to load labels:', loadError);
      error = loadError.message || 'Failed to load labels';
      loadedLabels = [];
    } finally {
      if (token === loadToken) internalLoading = false;
    }
  }

  function handleChange(selectedIds = []) {
    const selectedLabels = selectedIds
      .map((selectedId) => labels.find((label) => label.id === selectedId))
      .filter(Boolean);
    value = selectedLabels.map((label) => label.name);
    onSelect({ value, labels: selectedLabels });
  }

  async function createLabelNamed(name, key, token) {
    try {
      const newLabel = await createLabel(name);
      if (token !== loadToken) return null;
      if (newLabel) createdLabels = [...createdLabels, newLabel];
      return newLabel ?? null;
    } catch (createError) {
      if (token !== loadToken) return null;
      console.error('Failed to create label:', createError);
      errorToast(t('dialogs.alerts.failedToCreateLabel', { error: createError.message }));
      return null;
    } finally {
      if (token === loadToken) pendingCreates.delete(key);
    }
  }

  async function handleCreate(searchQuery) {
    if (!createLabel || loading) return false;
    const names = parseLabelValue(searchQuery);
    if (names.length === 0) return false;

    const token = loadToken;
    const seen = new Set();
    const resolvedIds = [];
    let allResolved = true;
    for (const name of names) {
      const key = name.toLowerCase();
      if (seen.has(key)) continue;
      seen.add(key);
      let label = labels.find((label) => label.name?.toLowerCase() === key);
      if (!label) {
        if (!pendingCreates.has(key)) pendingCreates.set(key, createLabelNamed(name, key, token));
        label = await pendingCreates.get(key);
        if (token !== loadToken) return;
      }
      if (label) resolvedIds.push(label.id);
      else allResolved = false;
    }

    const additions = resolvedIds.filter((id) => !valueAsIds.includes(id));
    if (additions.length) handleChange([...valueAsIds, ...new Set(additions)]);
    return allResolved;
  }
</script>

<BasePicker
  {id}
  value={valueAsIds}
  values={valueAsIds}
  {children}
  ariaLabel={resolvedPlaceholder}
  triggerTestid={children && testidPrefix ? testidPrefix : undefined}
  searchTestid={children && testidPrefix ? `${testidPrefix}-search` : undefined}
  items={labels}
  {loading}
  {error}
  placeholder={resolvedPlaceholder}
  {disabled}
  class={className}
  multiple
  allowCreate
  onCreate={handleCreate}
  separatorKeys={[',']}
  searchFields={['name']}
  getValue={(label) => label?.id}
  getLabel={(label) => label?.name ?? ''}
  optionTestid={testidPrefix ? (option) => `${testidPrefix}-option-${option.value}` : null}
  onOpen={() => { opened = true; onOpen?.(); }}
  onClose={() => { opened = false; onClose?.(); }}
  onChange={handleChange}
  onCancel={() => onCancel?.()}
>
  {#snippet itemSnippet({ item: label })}
    <LabelItemRow {label} />
  {/snippet}

  {#snippet noResultsSnippet({ searchQuery, onCreate })}
    <LabelCreateRow
      {searchQuery}
      oncreate={onCreate}
      testid={testidPrefix ? `${testidPrefix}-create` : 'label-picker-create'}
    />
  {/snippet}
</BasePicker>
