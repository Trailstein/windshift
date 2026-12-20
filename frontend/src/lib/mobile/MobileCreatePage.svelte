<script>
  import { onDestroy, untrack } from 'svelte';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import FileText from '@lucide/svelte/icons/file-text';
  import { items } from '../api/items.js';
  import Avatar from '../components/Avatar.svelte';
  import NativeSelect from '../components/NativeSelect.svelte';
  import WorkItemCustomField from '../forms/WorkItemCustomField.svelte';
  import { createWorkItem } from '../forms/createWorkItem.js';
  import WorkItemParentPicker from '../forms/WorkItemParentPicker.svelte';
  import DatePicker from '../pickers/DatePicker.svelte';
  import WorkspacePicker from '../pickers/WorkspacePicker.svelte';
  import { currentRoute, navigate } from '../router.js';
  import { t, translateError } from '../stores/i18n.svelte.js';
  import { WorkItemFormStore } from '../stores/workItemFormStore.svelte.js';
  import { workspacePermissions } from '../stores/workspacePermissions.svelte.js';
  import { workspacesStore } from '../stores/workspaces.svelte.js';
  import { autoGrow, enterMovesFocus } from '../utils/autoGrowTextarea.js';
  import { screenFieldHint } from '../utils/screenFields.js';
  import { objectDisplayName } from '../utils/systemLabels.js';
  import MobileConfirmSheet from './MobileConfirmSheet.svelte';
  import MobileEditorPage from './MobileEditorPage.svelte';
  import MobileOptionSheet from './MobileOptionSheet.svelte';
  import { loadMobileItemDetailSummary } from './mobileItemDetailData.js';
  import { useMobileDraft } from './useMobileDraft.svelte.js';
  import './mobileHeroFields.css';

  const store = new WorkItemFormStore();
  const form = $derived(store.formData);
  onDestroy(() => store.reset());

  const query = $derived($currentRoute.query);
  const isPersonal = $derived(query.mode === 'personal');
  const personalWorkspace = $derived($workspacesStore.personalWorkspace);
  const parentId = $derived(query.parent ? Number(query.parent) : null);
  const parent = $derived(store.parentItem);
  let parentErrored = $state(false);
  const parentLoading = $derived(parentId !== null && !parent && !parentErrored);
  const pageTitle = $derived(
    isPersonal ? t('mobile.create.personal') : parent ? t('mobile.create.child') : t('mobile.create.item')
  );
  let descriptionField = $state(null);
  let saving = $state(false);
  let error = $state('');
  let showOptionalFields = $state(false);
  let prioritySheetOpen = $state(false);
  let assigneeSheetOpen = $state(false);
  let milestoneSheetOpen = $state(false);
  let labelsSheetOpen = $state(false);

  const isDirty = $derived(form.name.trim() !== '');
  const draft = useMobileDraft({
    draftKey: () =>
      isPersonal
        ? 'ws-draft:m-create:personal'
        : parentId != null
          ? `ws-draft:m-create:child-${parentId}`
          : 'ws-draft:m-create:work',
    isDirty: () => isDirty,
    isSaving: () => saving,
    values: () => ({ title: form.name, description: form.description }),
    applyDraft: (saved) => {
      if (!form.name && typeof saved?.title === 'string') form.name = saved.title;
      if (!form.description && typeof saved?.description === 'string') form.description = saved.description;
    },
    shouldWrite: () => Boolean(form.name || form.description),
  });

  function canCreateIn(workspace) {
    return workspacePermissions.canCreate(workspace.id);
  }

  const canSubmit = $derived(
    !saving && (isPersonal
      ? isDirty && !!personalWorkspace
      : store.canSubmit && workspacePermissions.canCreate(form.workspace_id))
  );

  $effect(() => {
    if (isPersonal) {
      if (!personalWorkspace) workspacesStore.loadPersonalWorkspace();
      return;
    }
    const pid = parentId;
    if (pid == null) {
      untrack(() => store.init());
      return;
    }
    let cancelled = false;
    loadMobileItemDetailSummary(pid)
      .then((summary) => {
        if (cancelled) return;
        const item = summary?.item;
        if (!item?.workspace_id) throw new Error('Parent item not found');
        store.setWorkspace({ id: item.workspace_id });
        store.setParentItem(item, summary.available_sub_issue_types ?? []);
      })
      .catch((err) => {
        if (cancelled) return;
        console.error('Failed to load parent item:', err);
        parentErrored = true;
      });
    return () => { cancelled = true; };
  });

  $effect(() => {
    if (isPersonal || parentId != null || form.workspace_id) return;
    const choices = $workspacesStore.regularWorkspaces.filter(canCreateIn);
    if (!choices.length) return;
    untrack(() => {
      store.applyStoredWorkspace(choices);
      if (!form.workspace_id) store.setWorkspace(choices[0]);
    });
  });

  const priorityName = $derived(objectDisplayName(store.selectedPriority, 'priority') || null);
  const assigneeName = $derived(store.assigneeLabel(store.selectedAssignee));
  const milestoneNames = $derived(store.selectedMilestones.map((m) => m.name));
  const labelNames = $derived(store.selectedLabels.map((label) => label.name));

  async function submit() {
    if (!canSubmit) return;
    saving = true;
    error = '';
    try {
      const result = isPersonal
        ? await items.create({ title: form.name.trim(), workspace_id: personalWorkspace.id })
        : await createWorkItem(store);
      if (!result) return;
      draft.clearDraft();
      if (isPersonal) navigate('/m/personal', { replace: true });
      else navigate(`/m/items/${parent?.id ?? result.id}`, { replace: true });
    } catch (err) {
      console.error('Failed to create item:', err);
      const message = (err?.code || err?.errorCode || err?.message) ? translateError(err) : t('mobile.create.failed');
      error = store.recoverableItemId ? t('createModal.createdPartialError', { error: message }) : message;
    } finally {
      saving = false;
    }
  }

  function requestCancel() {
    if (isDirty) {
      draft.confirmDiscardOpen = true;
      return;
    }
    leave();
  }

  function discardAndLeave() {
    draft.clearDraft();
    draft.confirmDiscardOpen = false;
    leave();
  }

  function leave() {
    if (isPersonal) navigate('/m/personal', { replace: true });
    else if (parentId != null && parent) navigate(`/m/items/${parent.id}`, { replace: true });
    else navigate('/m', { replace: true });
  }
</script>

<MobileEditorPage
  title={pageTitle}
  saveLabel={isPersonal ? t('common.add') : t('common.create')}
  canSave={canSubmit}
  saving={saving}
  error={error || store.itemTypeError || store.validationErrors.join('. ')}
  onsave={submit}
  oncancel={requestCancel}
  dataTestid="mobile-create-page"
>
  {#if parentLoading}
    <p class="loading" data-testid="create-parent-loading">{t('mobile.create.loadingParent')}</p>
  {:else if parentErrored}
    <p class="error" data-testid="create-parent-error">{t('mobile.create.parentFailed')}</p>
  {:else}
    <div class="create" data-testid="create-form">
      {#if parent}
        <p class="parent" data-testid="create-parent">
          {t('mobile.create.under')} <strong>{parent.title}</strong>
        </p>
      {/if}

      <textarea
        class="hero-title"
        bind:value={form.name}
        placeholder={isPersonal ? t('mobile.create.taskTitle') : t('createModal.issueTitle')}
        autocomplete="off"
        rows={1}
        enterkeyhint="next"
        use:autoGrow={form.name}
        use:enterMovesFocus={{ next: descriptionField }}
        data-testid="create-title"
      ></textarea>
      {#if !isPersonal}
        <textarea
          class="hero-desc"
          bind:value={form.description}
          bind:this={descriptionField}
          rows={4}
          placeholder={screenFieldHint(store.screenFields, { system: 'description' }) || t('mobile.item.descriptionPlaceholder')}
          use:autoGrow={form.description}
          data-testid="create-description"
        ></textarea>
        {#if store.templateLocked}
          <span
            class="template-chip template-locked"
            title={t('mobile.create.enforcedTemplateHelp', { name: store.mandatoryTemplate.name })}
            data-testid="template-picker-locked"
          >
            <FileText size={14} style="flex-shrink: 0;" />
            <span>{t('mobile.create.enforcedTemplate', { name: store.mandatoryTemplate.name })}</span>
          </span>
        {:else if store.templateOptions.length}
          <label class="inline-field">
            <span>{t('workspaces.template')}</span>
            <NativeSelect
              value={store.pendingTemplateId ?? store.selectedTemplateId ?? ''}
              onchange={(id) => {
                if (id === '') store.selectedTemplateId = null;
                else store.applyTemplate(id);
              }}
              disabled={store.templatesLoading}
              dataTestid="template-picker"
              options={[
                { value: '', label: t('mobile.create.noTemplate') },
                ...store.templateOptions.map((template) => ({ value: template.id, label: template.name })),
              ]}
            />
          </label>
        {/if}

        {#if store.loadingScreenFields}
          <p class="loading">{t('mobile.create.loadingFields')}</p>
        {/if}

        {#each store.mainColumnCustomFields as { field, screenField } (field.id)}
          {@render customField(field, screenField.is_required)}
        {/each}
        {#if store.requiredCustomFields.length}
          <section class="field-section" data-testid="configured-required-fields">
            <h3>{t('mobile.create.requiredFields')}</h3>
            {#each store.requiredCustomFields as field (field.id)}
              {@render customField(field, true)}
            {/each}
          </section>
        {/if}

        {#if store.nonRequiredCustomFields.length}
          <section class="field-section optional" data-testid="configured-optional-fields">
            <button
              type="button"
              class="optional-toggle"
              data-testid="create-optional-toggle"
              onclick={() => showOptionalFields = !showOptionalFields}
            >
              <span>{t('mobile.create.optionalFields', { count: store.nonRequiredCustomFields.length })}</span>
              <span aria-hidden="true">{showOptionalFields ? '−' : '+'}</span>
            </button>
            {#if showOptionalFields}
              <div class="optional-body">
                {#each store.nonRequiredCustomFields as field (field.id)}
                  {@render customField(field, false)}
                {/each}
              </div>
            {/if}
          </section>
        {/if}
      {/if}
    </div>
  {/if}

  {#snippet footer()}
    {#if !isPersonal}
      <div class="chips-bar" data-testid="create-properties">
        <div class="chips-scroll">
          <div class="chip-wrap" data-testid="create-chip-workspace">
            <WorkspacePicker
              value={form.workspace_id}
              onSelect={(workspace) => store.setWorkspace(workspace)}
              multiple={false}
              disabled={parentId != null}
              filterWorkspace={canCreateIn}
              triggerTestid="create-workspace"
              searchTestid="create-workspace-search"
              optionTestid={(opt) => `create-workspace-option-${opt.value}`}
              ariaLabel={t('common.workspace')}
              placeholder={t('common.workspace')}
            >
              {#snippet trigger(name)}
                <span class="chip">
                  <span class="chip-value">{name}</span>
                  {#if parentId == null}<ChevronDown size={16} class="shrink-0" />{/if}
                </span>
              {/snippet}
            </WorkspacePicker>
          </div>
          <div class="chip chip-control" data-testid="create-chip-type">
            <NativeSelect
              value={String(form.item_type_id ?? '')}
              onchange={(id) => store.setItemType(Number(id))}
              disabled={!store.availableItemTypes.length}
              dataTestid="create-type"
              ariaLabel={t('common.type')}
              options={store.availableItemTypes.map((itemType) => ({ value: String(itemType.id), label: objectDisplayName(itemType, 'item_type') }))}
            />
          </div>
          {#if parentId == null && form.workspace_id}
            <div class="chip-wrap">
              <WorkItemParentPicker {store} placeholder={t('createModal.parent')} />
            </div>
          {/if}
          {#each store.configuredSystemFields as field (field.field_identifier)}
            {@render propertyChip(field, field.is_required === true)}
          {/each}
        </div>
      </div>
    {/if}
  {/snippet}
</MobileEditorPage>

<MobileConfirmSheet
  bind:isOpen={draft.confirmDiscardOpen}
  title={t('mobile.create.discardTitle')}
  message={t('mobile.create.discardMessage')}
  confirmLabel={t('common.discard')}
  cancelLabel={t('mobile.item.keepEditing')}
  destructive
  pushHistory={false}
  onconfirm={discardAndLeave}
  dataTestid="create-discard-sheet"
/>

{#if !isPersonal}
  <MobileOptionSheet
    bind:isOpen={prioritySheetOpen}
    title={t('common.priority')}
    options={store.priorityOptions ?? []}
    loading={!store.priorityOptions}
    getValue={(p) => p.id}
    getLabel={(p) => objectDisplayName(p, 'priority')}
    selectedValue={form.priority_id}
    allowClear={true}
    clearLabel={t('pickers.noPriority')}
    onSelect={(p) => (form.priority_id = p?.id ?? null)}
    onClear={() => (form.priority_id = null)}
    emptyText={t('mobile.create.noPriorities')}
    dataTestid="priority-sheet"
  >
    {#snippet row(p)}
      <span class="opt">
        <span class="opt-dot" style={p.color ? `background-color: ${p.color};` : ''}></span>
        {objectDisplayName(p, 'priority')}
      </span>
    {/snippet}
  </MobileOptionSheet>

  <MobileOptionSheet
    bind:isOpen={assigneeSheetOpen}
    title={t('common.assignee')}
    options={store.users}
    loading={!store.usersLoaded}
    getValue={(u) => u.id}
    getLabel={store.assigneeLabel}
    selectedValue={form.assignee_id}
    allowClear={true}
    clearLabel={t('common.unassigned')}
    onSelect={(u) => (form.assignee_id = u?.id ?? null)}
    onClear={() => (form.assignee_id = null)}
    emptyText={t('mobile.item.noAssignees')}
    dataTestid="create-assignee-sheet"
  >
    {#snippet row(u)}
      <span class="opt">
        <Avatar src={u.avatar_url} name={store.assigneeLabel(u)} size="xs" variant="teal" />
        <span class="assignee-option-label">{store.assigneeLabel(u)}</span>
        {#if u.username}
          <span class="assignee-option-handle">@{u.username}</span>
        {/if}
      </span>
    {/snippet}
  </MobileOptionSheet>

  <MobileOptionSheet
    bind:isOpen={milestoneSheetOpen}
    title={t('common.milestone')}
    options={store.milestones}
    getValue={(m) => m.id}
    getLabel={(m) => m.name}
    selectedValues={form.milestone_ids}
    multiple={true}
    onToggle={(m) => {
      form.milestone_ids = form.milestone_ids.includes(m.id)
        ? form.milestone_ids.filter((id) => id !== m.id)
        : [...form.milestone_ids, m.id];
    }}
    emptyText={t('mobile.create.noMilestones')}
    dataTestid="milestone-sheet"
  />

  <MobileOptionSheet
    bind:isOpen={labelsSheetOpen}
    title={t('common.labels')}
    options={store.labelOptions ?? []}
    loading={!store.labelOptions}
    getValue={(l) => l.id}
    getLabel={(l) => l.name}
    selectedValues={store.selectedLabelIds}
    multiple={true}
    onToggle={(label) => {
      store.selectedLabels = store.selectedLabelIds.includes(label.id)
        ? store.selectedLabels.filter((l) => l.id !== label.id)
        : [...store.selectedLabels, label];
    }}
    emptyText={t('pages.labelsEmpty')}
    dataTestid="labels-sheet"
  />
{/if}

{#snippet propertyChip(field, required)}
  <div class="chip-wrap" data-testid={`configured-system-${field.field_identifier}`}>
    {#if field.field_identifier === 'priority'}
      <button class="chip" class:filled={!!priorityName} onclick={() => (prioritySheetOpen = true)} data-testid="create-field-priority" type="button">
        {#if priorityName}<span class="chip-dot" style={`background-color: ${store.selectedPriority?.color || 'var(--ds-text-subtle)'};`}></span>{/if}
        <span class="chip-value" class:unset={!priorityName}>{priorityName ?? t('common.priority')}{#if required}<span class="req">*</span>{/if}</span>
      </button>
    {:else if field.field_identifier === 'assignee'}
      <button class="chip" class:filled={!!assigneeName} onclick={() => (assigneeSheetOpen = true)} data-testid="create-field-assignee" type="button">
        <span class="chip-value" class:unset={!assigneeName}>{assigneeName || t('common.assignee')}{#if required}<span class="req">*</span>{/if}</span>
      </button>
    {:else if field.field_identifier === 'team'}
      <div class="chip chip-control">
        <NativeSelect
          bind:value={form.team_id}
          ariaLabel={t('createModal.team')}
          dataTestid="create-field-team"
          options={[
            { value: null, label: t('createModal.team') },
            ...store.teams.map((team) => ({ value: team.id, label: team.name })),
          ]}
        />
      </div>
    {:else if field.field_identifier === 'milestone'}
      <button class="chip" class:filled={milestoneNames.length > 0} onclick={() => (milestoneSheetOpen = true)} data-testid="create-field-milestone" type="button">
        <span class="chip-value" class:unset={milestoneNames.length === 0}>{milestoneNames.length > 0 ? milestoneNames.join(', ') : t('common.milestone')}{#if required}<span class="req">*</span>{/if}</span>
      </button>
    {:else if field.field_identifier === 'labels'}
      <button class="chip" class:filled={labelNames.length > 0} onclick={() => (labelsSheetOpen = true)} data-testid="create-field-labels" type="button">
        <span class="chip-value" class:unset={labelNames.length === 0}>{labelNames.length > 0 ? labelNames.join(', ') : t('common.labels')}{#if required}<span class="req">*</span>{/if}</span>
      </button>
    {:else if field.field_identifier === 'iteration'}
      <div class="chip chip-control">
        <NativeSelect
          bind:value={form.iteration_id}
          ariaLabel={t('common.iteration')}
          options={[
            { value: null, label: t('common.iteration') },
            ...store.iterations.map((iteration) => ({ value: iteration.id, label: iteration.name })),
          ]}
        />
      </div>
    {:else if field.field_identifier === 'project'}
      <div class="chip chip-control">
        <NativeSelect
          bind:value={form.project_id}
          ariaLabel={t('common.project')}
          options={[
            { value: null, label: t('common.project') },
            ...store.timeProjects.map((project) => ({ value: project.id, label: project.name })),
          ]}
        />
      </div>
    {:else if field.field_identifier === 'due_date'}
      <label class="chip chip-control">
        <DatePicker inline bind:value={form.due_date} class="chip-input" ariaLabel={t('common.dueDate')} dataTestid="mobile-due-date" />
      </label>
    {:else if field.field_identifier === 'start_date'}
      <label class="chip chip-control">
        <DatePicker inline bind:value={form.start_date} class="chip-input" ariaLabel={t('common.startDate')} dataTestid="mobile-start-date" />
      </label>
    {:else if field.field_identifier === 'end_date'}
      <label class="chip chip-control">
        <DatePicker inline bind:value={form.end_date} class="chip-input" ariaLabel={t('common.endDate')} dataTestid="mobile-end-date" />
      </label>
    {:else if field.field_identifier === 'story_points'}
      <label class="chip chip-control">
        <input class="chip-input" type="number" min="0" step="0.5" bind:value={form.story_points} placeholder={t('items.storyPoints')} aria-label={t('items.storyPoints')} />
      </label>
    {:else if field.field_identifier === 'estimate' || field.field_identifier === 'estimate_minutes'}
      <label class="chip chip-control">
        <input class="chip-input" type="text" bind:value={form.estimate} placeholder={t('items.estimate')} aria-label={t('items.estimate')} />
      </label>
    {/if}
  </div>
{/snippet}

{#snippet customField(field, required)}
  <div class="field configured-field" data-testid={`configured-custom-${field.id}`}>
    <span>{field.name} {#if required}<strong>*</strong>{/if}</span>
    <WorkItemCustomField {store} {field} />
  </div>
{/snippet}

<style>
  .create { display: flex; flex-direction: column; gap: 0.5rem; }
  .parent { margin: 0 0 0.25rem; font-size: 0.8125rem; color: var(--ds-text-subtle); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  /* The borderless hero field styles are shared via mobileHeroFields.css;
     only the create page's description height differs. */
  .hero-desc {
    min-height: 5.5rem;
    resize: none;
  }

  /* In-flow secondary controls (template picker, custom fields) — minimal,
     borderless: a small label plus the control, no boxes. */
  .inline-field { display: flex; flex-direction: column; gap: 0.25rem; font-size: 0.75rem; color: var(--ds-text-subtle); margin-top: 0.5rem; }
  .inline-field :global(select) { font-size: max(0.9375rem, 16px); }

  .field { display: flex; flex-direction: column; gap: 0.3rem; font-size: 0.75rem; color: var(--ds-text-subtle); }
  .field strong { color: var(--ds-text-danger); }
  /* Borderless custom-field controls (CustomFieldRenderer emits boxed inputs
     shared with desktop — strip the boxes on the phone surface). */
  .configured-field :global(input),
  .configured-field :global(select),
  .configured-field :global(textarea) {
    border: none;
    background-color: transparent;
    padding-left: 0;
    margin-left: 1px; /* keep focus rings visually aligned */
    color: var(--ds-text);
    font-size: max(1rem, 16px);
  }

  /* Property chip bar (Linear-style): one pill per configured system
     property, horizontally scrollable, pinned above the safe area. */
  .chips-bar { min-width: 0; }
  .chips-scroll {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    overflow-x: auto;
    padding: 0.25rem 0;
    scrollbar-width: none;
  }
  .chips-scroll::-webkit-scrollbar { display: none; }
  .chip-wrap { flex-shrink: 0; }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    min-height: 38px;
    max-width: 11rem;
    padding: 0.3rem 0.85rem;
    border: none;
    border-radius: var(--radius-full, 9999px);
    background-color: var(--ds-background-neutral);
    color: var(--ds-text);
    font-size: max(0.9375rem, 16px);
    text-align: left;
    cursor: pointer;
  }
  button.chip:active { background-color: var(--ds-background-neutral-hovered); }
  .chip-value {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chip-value.unset { color: var(--ds-text-subtle); }
  .chip .req { color: var(--ds-text-danger); margin-left: 1px; }
  .chip-dot {
    width: 8px;
    height: 8px;
    border-radius: var(--radius-full, 9999px);
    flex-shrink: 0;
  }

  /* Native selects/dates/numbers inside chips. NativeSelect paints its own
     inline background/border — override with !important to stay borderless. */
  .chip-control { padding: 0; }
  .chip-control :global(select) {
    min-height: 38px;
    padding: 0.3rem 0.85rem !important;
    border: none !important;
    border-radius: var(--radius-full, 9999px) !important;
    background-color: transparent !important;
    color: var(--ds-text);
    font-size: max(0.9375rem, 16px);
    width: auto;
  }
  .chip-input {
    min-height: 32px;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--ds-text);
    font-family: inherit;
    font-size: max(0.9375rem, 16px);
  }
  .chip-input:focus { outline: none; }

  .opt { display: inline-flex; align-items: center; gap: 0.5rem; min-width: 0; }
  .assignee-option-label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; flex: 1; }
  .assignee-option-handle { color: var(--ds-text-subtle); font-size: 0.8125rem; flex-shrink: 0; }
  .opt-dot { width: 8px; height: 8px; border-radius: var(--radius-full, 9999px); background-color: var(--ds-icon-subtle, var(--ds-text-subtle)); flex-shrink: 0; }

  .field-section { border-top: 1px solid var(--ds-border); padding-top: 0.85rem; display: flex; flex-direction: column; gap: 0.75rem; margin-top: 0.75rem; }
  .field-section h3 { margin: 0; font-size: 0.75rem; text-transform: uppercase; letter-spacing: 0.04em; color: var(--ds-text-subtle); }
  .optional { gap: 0.5rem; }
  .optional-toggle { min-height: 44px; display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; padding: 0.6rem 0; border: 0; background: transparent; color: var(--ds-text); font-size: 0.875rem; font-weight: var(--ds-weight-medium); }
  .optional-body { display: flex; flex-direction: column; gap: 0.75rem; }
  .loading { margin: 0; font-size: 0.8125rem; color: var(--ds-text-subtle); }
  .error { margin: 0; font-size: 0.8125rem; color: var(--ds-text-danger, var(--ds-danger)); }

  .template-chip { display: inline-flex; align-items: center; gap: 0.4rem; padding: 0.25rem 0.5rem; border-radius: var(--radius-md, 6px); font-size: 0.8125rem; align-self: flex-start; }
  .template-locked {
    background-color: var(--ds-background-neutral); color: var(--ds-text-subtle); opacity: 0.8;
  }
</style>
