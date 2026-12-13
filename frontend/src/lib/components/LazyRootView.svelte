<script>
  import Button from './Button.svelte';
  import DelayedMount from './DelayedMount.svelte';
  import Spinner from './Spinner.svelte';
  import StateDisplay from './StateDisplay.svelte';
  import { t } from '../stores/i18n.svelte.js';
  import { isBrowserOffline, loadRootChunk, reloadPage } from '../utils/lazyLoadRecovery.js';

  let { loader, componentProps = {}, label = 'view' } = $props();
  const loadPromise = $derived.by(() => loadRootChunk(loader));
</script>

{#await loadPromise}
  <DelayedMount>
    <div
      class="flex flex-1 min-h-[40vh] items-center justify-center"
      style="color: var(--ds-text);"
      role="status"
      data-testid="root-view-loading"
      data-root-label={label}
    >
      <div class="text-center">
        <Spinner class="mx-auto mb-3" />
        <p class="text-sm" style="color: var(--ds-text-subtle);">{t('common.loading')}</p>
      </div>
    </div>
  </DelayedMount>
{:then loadedModule}
  {@const Component = loadedModule.default}
  <Component {...componentProps} />
{:catch}
  <div
    class="flex flex-1 min-h-[40vh] items-center justify-center px-6"
    style="color: var(--ds-text);"
    role="alert"
    data-testid="root-view-error"
    data-root-label={label}
  >
    <StateDisplay
      type="error"
      class="max-w-sm"
      title={t('errors.failedToLoad')}
      message={isBrowserOffline() ? t('errors.NETWORK_ERROR') : t('errors.loadFailedReloadHint')}
    >
      {#snippet action()}
        <Button variant="primary" size="large" dataTestid="root-view-reload" onclick={reloadPage}>
          {t('common.reload')}
        </Button>
      {/snippet}
    </StateDisplay>
  </div>
{/await}
