<script>
  import { BasePicker } from '.';
  import { t } from '../stores/i18n.svelte.js';

  let {
    value = $bindable(null),
    placeholder = '',
    class: className = '',
    disabled = false,
    labels = [],
    loading = false,
    onSelect = () => {},
    onCancel = () => {}
  } = $props();

  const resolvedPlaceholder = $derived(placeholder || t('pickers.allLabels'));

  function handleSelect(label) {
    onSelect({
      value: label ? label.id : null,
      label: label
    });
  }

  function handleCancel() {
    onCancel();
  }
</script>

<BasePicker
  bind:value
  items={labels}
  {loading}
  inputTestid="test-case-label-filter"
  optionTestid={option => `test-case-label-option-${option.value}`}
  ariaLabel={resolvedPlaceholder}
  placeholder={resolvedPlaceholder}
  {disabled}
  class={className}
  allowClear={true}
  searchFields={['name', 'description']}
  getValue={(label) => label?.id}
  getLabel={(label) => label?.name ?? ''}
  onSelect={handleSelect}
  onCancel={handleCancel}
>
  {#snippet itemSnippet({ item: label, isSelected })}
    <div class="flex items-center gap-3 flex-1 min-w-0">
      <!-- Color indicator -->
      <div class="flex-shrink-0">
        <div
          class="w-3 h-3 rounded-full"
          style="background-color: {label.color || '#9CA3AF'};"
        ></div>
      </div>

      <!-- Label name -->
      <span class="truncate">{label.name}</span>
    </div>
  {/snippet}
</BasePicker>
