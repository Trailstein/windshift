<script>
  import { onMount } from 'svelte';
  import { requirements } from '../../api/requirements.js';
  import Button from '../../components/Button.svelte';
  import Input from '../../components/Input.svelte';
  import { confirm } from '../../composables/useConfirm.js';
  import { t } from '../../stores/i18n.svelte.js';
  import { errorToast, successToast } from '../../stores/toasts.svelte.js';

  let { workspaceId } = $props();
  let settings = $state(null);
  let draft = $state('');
  let saving = $state(false);
  const segment = $derived(draft.trim().toUpperCase());
  const valid = $derived(/^[A-Z][A-Z0-9]{0,7}$/.test(segment));
  const example = $derived(`${settings?.workspace_key}-${segment}-${settings?.last_number || 1}`);

  async function loadSettings() {
    try {
      settings = await requirements.keySettings(workspaceId);
      draft = settings.segment;
    } catch (err) {
      errorToast(err?.message || t('requirements.loadError'));
    }
  }

  onMount(loadSettings);

  async function save() {
    if (!valid || saving || segment === settings.segment) return;
    saving = true;
    try {
      const existing = settings.last_number > 0;
      const next = segment;
      if (existing && !await confirm({
        title: t('requirements.changeKeys'),
        message: t('requirements.changeKeysMessage', {
          before: `${settings.workspace_key}-${settings.segment}-${settings.last_number}`,
          after: example,
        }),
        confirmText: t('requirements.changeKeys'),
        cancelText: t('common.cancel'),
        variant: 'warning',
      })) return;
      settings = await requirements.setKeySegment(workspaceId, {
        previous_segment: settings.segment,
        segment: next,
        confirm_existing: existing,
      });
      draft = settings.segment;
      successToast(t('common.saved'));
    } catch (err) {
      errorToast(err?.message || t('requirements.updateError'));
      if (err?.status === 409) await loadSettings();
    } finally {
      saving = false;
    }
  }
</script>

{#if settings}
  <div class="flex flex-wrap items-center gap-3 py-3 pl-11 pr-4">
    <div class="min-w-40 flex-1">
      <label for="requirement-key-segment" class="text-sm text-ds-text">{t('requirements.keySegment')}</label>
      <p id="requirement-key-hint" class="text-xs text-ds-text-subtle">{t('requirements.keyHint')}</p>
    </div>
    <div class="w-28">
      <Input
        id="requirement-key-segment"
        dataTestid="requirement-key-segment"
        ariaDescribedby="requirement-key-hint"
        ariaInvalid={!valid}
        bind:value={draft}
        maxlength={8}
        disabled={saving}
        class="uppercase"
      />
    </div>
    <span class="text-sm text-ds-text-subtle" dir="ltr" data-testid="requirement-key-preview">
      {valid ? example : '—'}
    </span>
    <Button size="sm" dataTestid="requirement-key-save" disabled={!valid || segment === settings.segment || saving} onclick={save}>
      {t('common.save')}
    </Button>
  </div>
{/if}
