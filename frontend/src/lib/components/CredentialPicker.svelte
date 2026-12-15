<script>
  import Select from './Select.svelte';
  import { t } from '../stores/i18n.svelte.js';

  let {
    credentials = [],
    value = $bindable(0),
    placeholder = t('settings.adminOperations.actionCapabilities.credential'),
    types = null,
    disabled = false,
    id = undefined,
    class: className = '',
    onchange = undefined,
  } = $props();

  const filtered = $derived(
    types && types.length
      ? credentials.filter((c) => types.includes(c.credential_type))
      : credentials
  );

  const options = $derived(
    filtered.map((c) => ({
      value: c.id,
      label: formatLabel(c),
    }))
  );

  function formatLabel(c) {
    return `${c.name} (${c.credential_type})`;
  }
</script>

{#if !options.length}
  {t('settings.adminOperations.actionCapabilities.noCredentials')}
{:else}
  <Select
    {id}
    class={className}
    bind:value
    options={options}
    placeholder={placeholder}
    disabled={disabled}
    {onchange}
  />
{/if}
