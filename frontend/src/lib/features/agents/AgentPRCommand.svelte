<script>
  import { onMount } from 'svelte';
  import { workspaces } from '../../api/workspaces.js';
  import Button from '../../components/Button.svelte';
  import TextField from '../../components/TextField.svelte';
  import { t } from '../../stores/i18n.svelte.js';
  import { workspacesStore } from '../../stores/workspaces.svelte.js';

  let { workspaceId, canEdit } = $props();
  let command = $state('');
  let draft = $state('');
  let editing = $state(false);
  let saving = $state(false);
  let error = $state('');
  const controller = new AbortController();

  onMount(() => {
    load();
    return () => controller.abort();
  });

  async function load() {
    error = '';
    try {
      const workspace = await workspaces.get(workspaceId, { signal: controller.signal });
      command = workspace.agent_pr_trigger_token;
    } catch (err) {
      if (!controller.signal.aborted) error = err.message || t('common.error');
    }
  }

  async function save(event) {
    event.preventDefault();
    if (!canEdit || saving || draft.trim() === command) return;
    saving = true;
    error = '';
    try {
      const workspace = await workspaces.update(workspaceId, { agent_pr_trigger_token: draft.trim() });
      command = workspace.agent_pr_trigger_token;
      workspacesStore.updateWorkspace(workspaceId, { agent_pr_trigger_token: command });
      editing = false;
    } catch (err) {
      error = t('workspaceSettings.failedToSave', { error: err.message || err });
    } finally {
      saving = false;
    }
  }
</script>

{#if command}
  <p class="mt-2 text-sm break-words text-ds-text-subtle" data-testid="agent-pr-command-example">
    {t('workspaceAgents.prCommand.example', { command })}
  </p>
  {#if canEdit && editing}
    <form class="mt-3 space-y-2" onsubmit={save}>
      <TextField
        label={t('workspaceAgents.prCommand.label')}
        helper={t('workspaceAgents.prCommand.help')}
        bind:value={draft}
        disabled={saving}
        maxlength={33}
        required
        error={error}
        oninput={() => error = ''}
        dataTestid="agent-pr-command-input"
      />
      {#if draft.trim().startsWith('@')}
        <p class="text-sm text-ds-text-warning">{t('workspaceAgents.prCommand.mention')}</p>
      {/if}
      <div class="flex gap-2">
        <Button type="submit" size="small" variant="primary" loading={saving}
          disabled={!draft.trim() || draft.trim() === command} dataTestid="agent-pr-command-save">
          {t('common.save')}
        </Button>
        <Button size="small" disabled={saving} onclick={() => editing = false} dataTestid="agent-pr-command-cancel">
          {t('common.cancel')}
        </Button>
      </div>
    </form>
  {:else if canEdit}
    <Button
      class="mt-2"
      size="small"
      variant="link"
      onclick={() => {
        draft = command;
        error = '';
        editing = true;
      }}
      dataTestid="agent-pr-command-edit"
    >
      {t('workspaceAgents.prCommand.edit')}
    </Button>
  {/if}
{:else if error}
  <p class="mt-2 text-sm" role="alert">{error}</p>
  <Button size="small" onclick={load} dataTestid="agent-pr-command-retry">{t('common.retry')}</Button>
{/if}
