<script>
  import Tabs from '../components/Tabs.svelte';
  import CapabilityManager from './CapabilityManager.svelte';
  import ActionCredentialManager from './ActionCredentialManager.svelte';
  import RunnerPoolManager from './RunnerPoolManager.svelte';
  import { currentRoute, updateQueryParams } from '../router.js';
  import Bolt from '@lucide/svelte/icons/bolt';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import Server from '@lucide/svelte/icons/server';
  import { useEventListener } from 'runed';
  import { t } from '../stores/i18n.svelte.js';
  import { workspacePermissions } from '../stores/workspacePermissions.svelte.js';

  let { workspaceId = null } = $props();
  const capabilitiesTab = $derived(workspaceId ? 'http-capabilities' : 'capabilities');
  const canManageClients = $derived(!workspaceId || workspacePermissions.canManageHTTPClients(workspaceId));
  let initialCredential = $state(null);
  const credentialsTab = $derived({ id: 'credentials', label: t('settings.adminOperations.tabs.credentials'), icon: KeyRound, testid: 'action-credentials-tab' });
  const clientsTab = $derived({ id: capabilitiesTab, label: t(workspaceId ? 'settings.adminOperations.tabs.httpCapabilities' : 'settings.adminOperations.tabs.capabilities'), icon: Bolt, testid: 'action-capabilities-tab' });

  const tabs = $derived(workspaceId ? [credentialsTab, ...(canManageClients ? [clientsTab] : [])] : [
    clientsTab, credentialsTab,
    { id: 'runners', label: t('settings.adminOperations.tabs.runnerPools'), icon: Server },
  ]);

  function tabFromRoute(route) {
    const requestedTab = route.query?.tab;
    return tabs.find((tab) => tab.id === requestedTab)?.id ?? tabs[0].id;
  }

  function setRouteTab(tab) {
    if (!tabs.some((item) => item.id === tab)) return;
    updateQueryParams({ tab: tab === tabs[0].id ? null : tab }, { push: true });
  }

  const activeTab = $derived(tabFromRoute($currentRoute));

  function createClient(credential) {
    initialCredential = credential;
    setRouteTab(capabilitiesTab);
  }

  useEventListener(() => window, 'action-capabilities-tab-switch', (/** @type {CustomEvent<{tab?: string}>} */ event) => {
    if (!workspaceId) setRouteTab(event.detail?.tab);
  });
</script>

<div class="space-y-4">
  <Tabs {tabs} {activeTab} onTabChange={({ tab }) => setRouteTab(tab)}>
    {#if activeTab === capabilitiesTab && canManageClients}
      <CapabilityManager {workspaceId} {initialCredential} onConsumed={() => (initialCredential = null)} />
    {:else if activeTab === 'credentials'}
      <ActionCredentialManager {workspaceId} onCreateClient={canManageClients ? createClient : null} />
    {:else if activeTab === 'runners'}
      <RunnerPoolManager />
    {/if}
  </Tabs>
</div>
