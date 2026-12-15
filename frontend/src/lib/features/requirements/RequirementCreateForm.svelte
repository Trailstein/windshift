<script>
  import { onMount } from 'svelte';
  import PageCanvas from '../pages/PageCanvas.svelte';
  import PageEditor from '../pages/PageEditor.svelte';
  import PageToolbar from '../pages/PageToolbar.svelte';
  import RequirementProperties from './RequirementProperties.svelte';
  import { t } from '../../stores/i18n.svelte.js';
  import { confirm } from '../../composables/useConfirm.js';
  import {
    DEFAULT_REQUIREMENT_STATUS,
    DEFAULT_REQUIREMENT_TYPE,
    applyStarterTemplate,
    shouldConfirmTemplateReplace,
  } from './requirementFormHelpers.js';

  let {
    workspaceId,
    types,
    users,
    usersLoading,
    title = $bindable(''),
    content = $bindable(''),
    requirementType = $bindable(DEFAULT_REQUIREMENT_TYPE),
    status = $bindable(DEFAULT_REQUIREMENT_STATUS),
    ownerId = $bindable(null),
    parent = $bindable(null),
    contentTouched = $bindable(false),
    saving = false,
  } = $props();

  let previousRequirementType = $derived(types.find((type) => type.default).id);
  let editorKey = $state(0);
  let editor = $state(null);
  let titleInputEl = $state(null);
  let canvasExpanded = $state(true);
  let mode = $state('edit');

  onMount(() => {
    titleInputEl?.focus();
  });

  export function getMarkdown() {
    return mode === 'read' ? content : editor?.getMarkdown() ?? content;
  }

  function changeMode(next) {
    if (mode === next) return;
    if (mode === 'edit') {
      const markdown = getMarkdown();
      if (markdown !== content) contentTouched = true;
      content = markdown;
    }
    mode = next;
  }

  function applyTemplate(type) {
    content = applyStarterTemplate(type, t, types);
    contentTouched = false;
    editorKey += 1;
  }

  async function confirmReplace() {
    const markdown = getMarkdown();
    if (!shouldConfirmTemplateReplace(markdown, contentTouched || markdown !== content)) return true;
    return confirm({
      title: t('requirements.fieldType'),
      message: t('requirements.templates.replaceConfirm'),
      confirmText: t('common.confirm'),
      cancelText: t('common.cancel'),
      variant: 'info',
    });
  }

  async function handleTypeChange() {
    const newType = requirementType;
    const oldType = previousRequirementType;
    if (newType === oldType) return;

    if (!(await confirmReplace())) {
      requirementType = oldType;
      return;
    }

    applyTemplate(newType);
    previousRequirementType = newType;
  }

  export async function resetToTemplate() {
    if (await confirmReplace()) applyTemplate(requirementType);
  }

  function onContentInput() {
    contentTouched = true;
  }
</script>

<div class="flex min-h-0 flex-1 flex-col overflow-y-auto @container/pages [--page-gutter:clamp(1rem,4cqi,3rem)]" data-testid="requirement-create-form">
  <PageCanvas expanded={canvasExpanded} requirementContext>
    <PageToolbar
      {workspaceId}
      {title}
      titleLabel={t('requirements.fieldTitle')}
      titleTestid="requirement-create-title"
      bind:titleInputEl
      bind:canvasExpanded
      bind:mode={() => mode, changeMode}
      canEditPage={!saving}
      onTitleInput={(event) => (title = event.currentTarget.value)}
      onTitleEnter={() => editor?.focus()}
    />
    <div class="-mt-2 px-(--page-gutter)">
      <RequirementProperties
        {workspaceId}
        {types}
        {users}
        {usersLoading}
        bind:requirementType
        bind:status
        {ownerId}
        {parent}
        disabled={saving}
        {saving}
        onTypeChange={handleTypeChange}
        onOwnerChange={(user) => (ownerId = user?.id ?? null)}
        onParentChange={(page) => (parent = page)}
      />
    </div>
    {#key editorKey}
      <PageEditor
        bind:this={editor}
        bind:content
        {workspaceId}
        readonly={saving || mode === 'read'}
        onContentChange={onContentInput}
        testId="requirement-create-editor"
      />
    {/key}
  </PageCanvas>
</div>
