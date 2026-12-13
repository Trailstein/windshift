<script>
  const dialogId = $props.id();
  import Button from './Button.svelte';
  import ModalBackdrop from './ModalBackdrop.svelte';
  import Spinner from './Spinner.svelte';
  import StateDisplay from './StateDisplay.svelte';
  import { t } from '../stores/i18n.svelte.js';
  import { isBrowserOffline, loadRootChunk, reloadPage } from '../utils/lazyLoadRecovery.js';

  let {
    loader,
    componentProps = {},
    label = 'dialog',
    isOpen = $bindable(false),
  } = $props();
  const loadPromise = $derived.by(() => loadRootChunk(loader));
</script>

{#await loadPromise}
  <ModalBackdrop
    show={true}
    opacity={0.4}
    closeOnClick={false}
    closeOnEscape={false}
    ariaLabelledBy="{dialogId}-loading"
  >
    <div
      class="rounded-lg px-6 py-5 text-center"
      style="background-color: var(--ds-surface-raised); color: var(--ds-text); box-shadow: var(--ds-shadow-raised);"
      role="status"
      data-testid="root-dialog-loading"
      data-root-label={label}
    >
      <Spinner class="mx-auto mb-3" />
      <p id="{dialogId}-loading" class="text-sm" style="color: var(--ds-text-subtle);">
        {t('common.loading')}
      </p>
    </div>
  </ModalBackdrop>
{:then loadedModule}
  {@const Component = loadedModule.default}
  <Component {...componentProps} bind:isOpen />
{:catch}
  <ModalBackdrop show={true} opacity={0.4} closeOnClick={false} closeOnEscape={false}>
    <div
      class="mx-2 max-w-sm rounded-lg px-6 py-5 text-center"
      style="background-color: var(--ds-surface-raised); color: var(--ds-text); box-shadow: var(--ds-shadow-raised);"
      role="alert"
      data-testid="root-dialog-error"
      data-root-label={label}
    >
      <StateDisplay
        type="error"
        title={t('errors.failedToLoad')}
        message={isBrowserOffline() ? t('errors.NETWORK_ERROR') : t('errors.loadFailedReloadHint')}
      >
        {#snippet action()}
          <!-- shortcut-guard-exempt: reloading after a failed chunk load is a recovery action, not a form submission. -->
          <Button
            variant="primary"
            size="large"
            dataTestid="root-dialog-reload"
            onclick={reloadPage}
          >
            {t('common.reload')}
          </Button>
        {/snippet}
      </StateDisplay>
    </div>
  </ModalBackdrop>
{/await}
