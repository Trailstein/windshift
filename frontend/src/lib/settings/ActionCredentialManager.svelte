<script>
  import { actionCredentials } from '../api/ai.js';
  import ActionCredentialsManager from './ActionCredentialsManager.svelte';

  let { workspaceId = null, onCreateClient = null } = $props();

  const api = $derived(workspaceId ? {
    list: () => actionCredentials.getForWorkspace(workspaceId),
    create: (data) => actionCredentials.createForWorkspace(workspaceId, data),
    update: (id, data) => actionCredentials.updateForWorkspace(workspaceId, id, data),
    rotate: (id, secret) => actionCredentials.rotateForWorkspace(workspaceId, id, secret),
    remove: (id) => actionCredentials.deleteForWorkspace(workspaceId, id),
  } : {
    list: () => actionCredentials.getAllGlobal(),
    create: (data) => actionCredentials.createGlobal(data),
    update: (id, data) => actionCredentials.updateGlobal(id, data),
    rotate: (id, secret) => actionCredentials.rotateGlobal(id, secret),
    remove: (id) => actionCredentials.deleteGlobal(id),
  });

  const prefix = $derived(workspaceId ? 'workspace-credential' : 'admin-credential');
  const testids = $derived({
    add: `${prefix}-add`,
    empty: `${prefix}s-empty`,
    nameInput: `${prefix}-name-input`,
    secretInput: `${prefix}-secret-input`,
    rotateInput: `${prefix}-rotate-input`,
    rowPrefix: prefix,
  });

  const i18n = $derived({
    title: 'settings.adminOperations.actionCredentials.title',
    subtitle: workspaceId ? 'workspaceSettings.actionCredentials.description' : 'settings.adminOperations.actionCredentials.subtitle',
    add: 'settings.adminOperations.actionCredentials.add',
    empty: workspaceId ? 'workspaceSettings.actionCredentials.empty' : 'settings.adminOperations.actionCredentials.empty',
    addFirst: 'settings.adminOperations.actionCredentials.addFirst',
  });
</script>

<ActionCredentialsManager mode={workspaceId ? 'workspace' : 'global'} {workspaceId} {api} {i18n} {testids} {onCreateClient} />
