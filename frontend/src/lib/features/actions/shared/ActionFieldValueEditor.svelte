<script>
  import { search } from '../../../api/misc.js';
  import Button from '../../../components/Button.svelte';
  import FormField from '../../../components/FormField.svelte';
  import Input from '../../../components/Input.svelte';
  import DatePicker from '../../../pickers/DatePicker.svelte';
  import ItemPicker from '../../../pickers/ItemPicker.svelte';
  import MilestoneCombobox from '../../../pickers/MilestoneCombobox.svelte';
  import UserPicker from '../../../pickers/UserPicker.svelte';
  import { createStatusPickerConfig, iterationPickerConfig, priorityPickerConfig, projectPickerConfig } from '../../../pickers/pickerConfigs.js';
  import { t } from '../../../stores/i18n.svelte.js';
  import PlaceholderFieldLabel from '../PlaceholderFieldLabel.svelte';
  import { actionField, fieldOptionLabel, fieldReferenceLabel, fieldValueError, isCalendarValue, referenceIDs } from './actionFieldValues.js';

  let { config, data, condition = false, saved = null, onChange, onShowReference = () => {} } = $props();
  let field = $derived(actionField(config, data));
  let multiple = $derived(field.multiple && !condition);
  let value = $derived(String(config?.value ?? ''));
  let ids = $derived(referenceIDs(value, multiple));
  let id = $derived(condition ? 'config-condition-value' : 'config-set-field-value');
  let label = $derived(t(condition ? 'actions.config.compareValue' : 'actions.config.value'));
  let calendar = $derived(field.type === 'date');
  let mode = $state(null);
  let requiresRaw = $derived(field.source ? ids === null : calendar && !isCalendarValue(value));
  let raw = $derived(mode === 'raw' || (mode === null && requiresRaw));
  let error = $derived(fieldValueError(config, field, condition, t, saved));
  let query = $state('');
  let results = $state([]);
  let searching = $state(false);
  let failed = $state(false);
  let parent = $derived(field.source === 'parents');
  let loading = $derived(field.lookup?.state === 'loading');
  let lookupFailed = $derived(!raw && (failed || field.lookup?.state === 'error'));
  let modeLabel = $derived(raw
    ? (calendar ? 'useCalendar' : 'usePicker')
    : condition ? 'useID' : calendar ? 'useTemplate' : 'useDynamic');
  let options = $derived(parent && query ? results : (field.lookup?.items || []));
  let pickerConfig = $derived({
    ...({
      priorities: priorityPickerConfig,
      statuses: createStatusPickerConfig(data.statusCategories?.items || []),
      iterations: iterationPickerConfig,
      projects: projectPickerConfig,
    }[field.source]),
    primary: { text: optionLabel },
    getLabel: optionLabel,
  });

  $effect(() => {
    const workspaceId = data.workspaceId;
    const text = query.trim();
    failed = false;
    results = [];
    searching = false;
    if (!parent || !workspaceId || !text) return;
    const controller = new AbortController();
    searching = true;
    search.items({ query: text, workspaceIds: [workspaceId], limit: 30, signal: controller.signal })
      .then((items) => {
        if (!controller.signal.aborted) results = items.filter((item) => item.workspace_id === workspaceId);
      })
      .catch(() => { if (!controller.signal.aborted) failed = true; })
      .finally(() => { if (!controller.signal.aborted) searching = false; });
    return () => controller.abort();
  });

  function optionLabel(item) {
    return fieldOptionLabel(field.source, item, options);
  }

  function missingLabel(id) {
    return id ? fieldReferenceLabel(field, id, t) : '';
  }

  function update(next, display = '') {
    const value = String(next ?? '');
    onChange(condition ? { value } : { value, value_display_name: display });
  }

  function select(item) {
    if (multiple) {
      update(JSON.stringify(item), item.map(missingLabel).join(', '));
    } else {
      update(item?.id, item && !parent ? optionLabel(item) : '');
    }
  }
</script>

<div data-testid="action-field-value">
  <FormField {id} label={condition ? label : ''} labelSize="xs" class="mb-0"
    error={requiresRaw && error ? error : lookupFailed ? t('errors.failedToLoad') : ''}>
    {#if !condition}
      <PlaceholderFieldLabel forId={id} {label} onShowReference={() => onShowReference()} />
    {/if}
    {#if raw || (!field.source && !calendar)}
      <Input {id} {value} oninput={(e) => {
        if (raw) mode = 'raw';
        update(e.currentTarget.value);
      }} />
    {:else if calendar}
      <DatePicker {id} value={requiresRaw ? '' : value} ariaLabel={label} onchange={(date) => update(date)} />
    {:else if field.source === 'users'}
      <UserPicker value={ids?.[0] ?? null} users={options} {loading}
        ariaLabel={label} showUnassigned={!condition} resolveMissingLabel={missingLabel} onSelect={select} />
    {:else if field.source === 'milestones'}
      <MilestoneCombobox value={multiple ? (ids || []) : (ids?.[0] ?? null)}
        {multiple} workspaceId={data.workspaceId} milestones={options} {loading}
        allowCreate={false} showUnassigned={!condition} resolveMissingLabel={missingLabel}
        onSelect={(selection) => select(multiple ? selection.ids : selection.milestone)} />
    {:else}
      <ItemPicker {id} items={options} value={ids?.[0] ?? null} values={ids || []}
        config={pickerConfig} multiSelect={multiple} ariaLabel={label}
        placeholder={parent ? t('actions.config.searchParent') : t('pickers.select')}
        allowClear={!condition && field.name !== 'status_id'}
        loading={searching || loading} resolveMissingLabel={missingLabel}
        searchTestid="action-value-search" optionTestid={(opt) => `action-value-option-${opt.value}`}
        onSearchChange={parent ? (text) => { query = text; } : null}
        onSelect={select} />
    {/if}
    {#if !raw && requiresRaw}
      <p class="mt-1 text-xs text-ds-text-subtle break-all">{t('actions.config.currentValue', { value })}</p>
    {/if}
  </FormField>
  {#if field.source || (calendar && !condition)}
    <Button variant="link" size="small" class="mt-1" dataTestid="action-value-mode"
      onclick={() => { mode = raw ? 'picker' : 'raw'; }}>
      {t(`actions.config.${modeLabel}`)}
    </Button>
  {/if}
</div>
