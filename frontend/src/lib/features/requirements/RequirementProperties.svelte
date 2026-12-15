<script>
  import IconChevronDown from '@tabler/icons-svelte-runes/icons/chevron-down';
  import IconHierarchy from '@tabler/icons-svelte-runes/icons/hierarchy';
  import IconUser from '@tabler/icons-svelte-runes/icons/user';
  import Avatar from '../../components/Avatar.svelte';
  import Lozenge from '../../components/Lozenge.svelte';
  import ItemPicker from '../../pickers/ItemPicker.svelte';
  import PagePicker from '../../pickers/PagePicker.svelte';
  import UserPicker from '../../pickers/UserPicker.svelte';
  import { t } from '../../stores/i18n.svelte.js';
  import { formatRequirementOwnerLabel } from './requirementFormHelpers.js';
  import { requirementStatusOptions, requirementStatusLozenge } from './requirementStatuses.js';
  import { requirementTypeLabel, requirementTypeOptions } from './requirementTypes.js';

  let {
    workspaceId,
    types,
    requirementType = $bindable(),
    status = $bindable(),
    ownerId,
    users,
    usersLoading,
    parent = null,
    disabled,
    saving,
    onTypeChange,
    onStatusChange = undefined,
    onOwnerChange,
    onParentChange = undefined,
  } = $props();

  const creating = $derived(!!onParentChange);
  const typeLabel = $derived(requirementTypeLabel(t, requirementType, types));
  const statusLabel = $derived(t(`requirements.status.${status}`));
  const owner = $derived(users.find((user) => user.id === ownerId));
  const ownerLabel = $derived(ownerId
    ? formatRequirementOwnerLabel(owner) || `#${ownerId}`
    : t('pickers.unassigned'));
  const parentLabel = $derived(parent ? parent.title || `#${parent.id}` : t('pages.moveRoot'));
</script>

<div class="properties flex min-w-0 max-w-full flex-wrap items-center gap-x-3 gap-y-1" aria-busy={saving}>
  <div class="min-w-0 max-w-full">
    <ItemPicker
      id={creating ? 'requirement-create-type' : undefined}
      optionTestid={(option) => `requirement-${creating ? 'create-' : ''}type-option-${option.value}`}
      bind:value={requirementType}
      items={requirementTypeOptions(t, types)}
      ariaLabel={`${t('requirements.fieldType')}: ${typeLabel}`}
      config={{ getValue: (option) => option.value }}
      allowClear={false}
      {disabled}
      onSelect={onTypeChange}
    >
      <div class="meta-value" title={t('requirements.fieldType')}>
        <span class="meta-value__text" data-testid="page-requirement-type">{typeLabel}</span>
        {#if !disabled}<IconChevronDown size={12} aria-hidden="true" />{/if}
      </div>
    </ItemPicker>
  </div>
  <div class="min-w-0 max-w-full">
    <ItemPicker
      id={creating ? 'requirement-create-status' : undefined}
      optionTestid={(option) => `requirement-${creating ? 'create-' : ''}status-option-${option.value}`}
      bind:value={status}
      items={requirementStatusOptions(t)}
      ariaLabel={`${t('requirements.fieldStatus')}: ${statusLabel}`}
      config={{ getValue: (option) => option.value }}
      allowClear={false}
      {disabled}
      onSelect={onStatusChange}
    >
      <div class="meta-value" title={t('requirements.fieldStatus')} data-testid="requirement-status">
        <Lozenge color={requirementStatusLozenge(status)}>{statusLabel}</Lozenge>
        {#if !disabled}<IconChevronDown size={12} aria-hidden="true" />{/if}
      </div>
    </ItemPicker>
  </div>
  <div class="min-w-0 max-w-full">
    <UserPicker
      value={ownerId}
      {users}
      loading={usersLoading}
      placeholder={t('pickers.unassigned')}
      ariaLabel={`${t('requirements.fieldOwner')}: ${ownerLabel}`}
      showUnassigned
      {disabled}
      onSelect={onOwnerChange}
    >
      <div class="meta-value" title={t('requirements.fieldOwner')} data-testid="requirement-owner">
        <span class="flex shrink-0" aria-hidden="true">
          {#if ownerId}
            <Avatar src={owner?.avatar_url} name={ownerLabel} size="2xs" variant="neutral" />
          {:else}
            <IconUser size={16} />
          {/if}
        </span>
        <span class="meta-value__text">{ownerLabel}</span>
        {#if !disabled}<IconChevronDown size={12} aria-hidden="true" />{/if}
      </div>
    </UserPicker>
  </div>
  {#if creating}
    <div class="min-w-0 max-w-full">
      <PagePicker
        id="requirement-create-parent"
        inputTestid="requirement-parent-search"
        optionTestid={(option) => `requirement-parent-option-${option.value ?? 'root'}`}
        {workspaceId}
        value={parent?.id}
        ariaLabel={`${t('requirements.fieldParent')}: ${parentLabel}`}
        {disabled}
        onSelect={onParentChange}
      >
        <div class="meta-value" title={t('requirements.fieldParent')}>
          <IconHierarchy size={16} aria-hidden="true" />
          <span class="max-w-64 truncate">{parentLabel}</span>
          {#if !disabled}<IconChevronDown size={12} aria-hidden="true" />{/if}
        </div>
      </PagePicker>
    </div>
  {/if}
</div>

<style>
  .meta-value {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    min-height: 2rem;
    padding: 0.25rem 0.375rem;
    font-size: 0.8125rem;
    color: var(--ds-text-subtle);
  }
  .meta-value__text {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .meta-value :global(svg) {
    flex-shrink: 0;
  }
  .properties :global([role='combobox']) {
    border-radius: 0.25rem;
  }
  .properties :global([role='combobox'][aria-disabled='false']) {
    cursor: pointer;
  }
  .properties :global([role='combobox'][aria-disabled='false']:hover),
  .properties :global([role='combobox'][aria-expanded='true']) {
    background: var(--ds-background-neutral-hovered);
  }
  .properties :global([role='combobox']:focus-visible) {
    outline: 2px solid var(--ds-border-focused);
    outline-offset: 2px;
  }
</style>
