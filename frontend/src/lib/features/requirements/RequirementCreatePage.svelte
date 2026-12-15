<script>
  import { onMount } from 'svelte';
  import ArrowLeft from '@tabler/icons-svelte-runes/icons/arrow-left';
  import { pages } from '../../api/pages.js';
  import { requirements } from '../../api/requirements.js';
  import { getAssignableUsers } from '../../api/users.js';
  import { currentRoute, navigate } from '../../router.js';
  import { pagesTreeRefresh } from '../pages/pagesTreeRefresh.svelte.js';
  import { authStore } from '../../stores/auth.svelte.js';
  import { t } from '../../stores/i18n.svelte.js';
  import { workspacePermissions } from '../../stores/workspacePermissions.svelte.js';
  import { confirm } from '../../composables/useConfirm.js';
  import Button from '../../components/Button.svelte';
  import RequirementCreateForm from './RequirementCreateForm.svelte';
  import {
    DEFAULT_REQUIREMENT_STATUS,
    DEFAULT_REQUIREMENT_TYPE,
    applyStarterTemplate,
    canCreateRequirement,
    defaultRequirementOwnerId,
  } from './requirementFormHelpers.js';

  let { workspaceId } = $props();

  let title = $state('');
  let content = $state('');
  let requirementType = $state(DEFAULT_REQUIREMENT_TYPE);
  let status = $state(DEFAULT_REQUIREMENT_STATUS);
  let ownerId = $state(null);
  let parent = $state(null);
  let users = $state([]);
  let usersLoading = $state(true);
  let contentTouched = $state(false);
  let saving = $state(false);
  let error = $state('');
  let formRef = $state(null);
  let types = $state([]);

  const listUrl = $derived(`/workspaces/${workspaceId}/requirements`);
  const isDirty = $derived(title.trim() !== '' || contentTouched);

  onMount(async () => {
    if (!canCreateRequirement(workspacePermissions, workspaceId)) {
      navigate(listUrl, { replace: true });
      return;
    }
    const currentUserId = authStore.currentUser?.id ?? null;
    ownerId = currentUserId;
    const parentId = Number($currentRoute.query.parent);
    if (parentId) {
      parent = { id: parentId };
      void pages.getPage(workspaceId, parentId).then((page) => {
        if (parent?.id === parentId) parent = { id: page.id, title: page.title };
      }).catch((err) => {
        if (parent?.id === parentId) error = err?.message || t('requirements.loadError');
      });
    }
    try {
      const settings = await requirements.typeSettings(workspaceId);
      types = settings.types;
      requirementType = types.find((type) => type.default).id;
      content = applyStarterTemplate(requirementType, t, types);
    } catch (err) {
      error = err?.message || t('requirements.loadError');
      return;
    }
    try {
      users = (await getAssignableUsers(workspaceId)) ?? [];
      if (ownerId === currentUserId) ownerId = defaultRequirementOwnerId(currentUserId, users);
    } catch {
      users = [];
    } finally {
      usersLoading = false;
    }
  });

  $effect(() => {
    function onBeforeUnload(event) {
      if (!isDirty) return;
      event.preventDefault();
      event.returnValue = '';
    }

    window.addEventListener('beforeunload', onBeforeUnload);
    return () => window.removeEventListener('beforeunload', onBeforeUnload);
  });

  async function confirmDiscard() {
    return confirm({
      title: t('common.discardChanges'),
      message: t('dialogs.confirmations.discardChanges'),
      confirmText: t('common.discard'),
      cancelText: t('pages.discardCancel'),
      variant: 'warning',
    });
  }

  async function goBack() {
    if (isDirty) {
      const ok = await confirmDiscard();
      if (!ok) return;
    }
    navigate(listUrl);
  }

  async function submit() {
    if (!title.trim()) {
      error = t('requirements.createTitleRequired');
      return;
    }

    content = formRef?.getMarkdown() ?? content;
    saving = true;
    error = '';
    try {
      const created = await requirements.create(workspaceId, {
        title: title.trim(),
        content,
        requirement_type: requirementType,
        status,
        owner_id: ownerId,
        parent_id: parent?.id ?? null,
      });
      pagesTreeRefresh.bump();
      navigate(`/workspaces/${workspaceId}/requirements/${created.requirement_number}`);
    } catch (err) {
      error = err?.message || t('requirements.createError');
    } finally {
      saving = false;
    }
  }
</script>

<section
  class="flex h-full min-h-0 min-w-0 flex-col"
  data-testid="requirement-create-page"
  aria-label={t('requirements.create')}
>
  <header class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-ds-border px-4 py-2.5">
    <Button
      variant="ghost"
      size="small"
      icon={ArrowLeft}
      onclick={goBack}
      disabled={saving}
      dataTestid="requirement-create-back"
    >
      {t('requirements.backToList')}
    </Button>
    <div class="flex flex-wrap items-center gap-2">
      <Button
        variant="ghost"
        size="small"
        onclick={() => formRef?.resetToTemplate()}
        disabled={saving || !formRef}
        dataTestid="requirement-create-reset"
      >
        {t('requirements.templates.reset')}
      </Button>
      <Button
        variant="primary"
        size="small"
        onclick={submit}
        loading={saving}
        disabled={!types.length}
        dataTestid="requirement-create-submit"
      >
        {t('requirements.create')}
      </Button>
    </div>
  </header>

  {#if error}
    <p class="px-4 py-2 text-sm text-ds-text-danger" role="alert">{error}</p>
  {/if}

  {#if types.length}
    <RequirementCreateForm
      {types}
      {users}
      {usersLoading}
      bind:this={formRef}
      {workspaceId}
      bind:title
      bind:content
      bind:requirementType
      bind:status
      bind:ownerId
      bind:parent
      bind:contentTouched
      {saving}
    />
  {/if}
</section>
