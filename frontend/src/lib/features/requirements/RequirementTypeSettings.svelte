<script>
  import { tick } from 'svelte';
  import Plus from '@tabler/icons-svelte-runes/icons/plus';
  import { requirements } from '../../api/requirements.js';
  import Button from '../../components/Button.svelte';
  import Checkbox from '../../components/Checkbox.svelte';
  import FormField from '../../components/FormField.svelte';
  import Input from '../../components/Input.svelte';
  import Textarea from '../../components/Textarea.svelte';
  import DialogFooter from '../../dialogs/DialogFooter.svelte';
  import Modal from '../../dialogs/Modal.svelte';
  import ModalHeader from '../../dialogs/ModalHeader.svelte';
  import { t } from '../../stores/i18n.svelte.js';
  import { errorToast, successToast } from '../../stores/toasts.svelte.js';
  import { REQUIREMENT_TYPES, requirementTypeLabel } from './requirementTypes.js';
  import { getRequirementStarterContent } from './requirementStarterTemplates.js';

  let { workspaceId } = $props();
  let open = $state(false);
  let loading = $state(false);
  let saving = $state(false);
  let version = $state(0);
  let types = $state([]);
  let index = $state(0);
  let nameInput = $state(null);
  const selected = $derived(types[index]);
  const invalid = $derived.by(() => {
    const names = new Set();
    return types.some(({ name }) => {
      const key = name.trim().toLowerCase();
      if (!key || names.has(key)) return true;
      names.add(key);
      return false;
    });
  });

  async function configure() {
    loading = true;
    try {
      const settings = await requirements.typeSettings(workspaceId);
      version = settings.version;
      types = settings.types.map((type) => ({
        ...type,
        inheritName: !type.name,
        inheritTemplate: type.template == null,
        name: requirementTypeLabel(t, type.id, settings.types),
        template: type.template ?? getRequirementStarterContent(type.id, t),
      }));
      index = types.findIndex((type) => type.default);
      open = true;
    } catch (err) {
      errorToast(err?.message || t('requirements.loadError'));
    } finally {
      loading = false;
    }
  }

  async function addType() {
    types.push({ id: '', name: '', enabled: true, default: false, template: '' });
    index = types.length - 1;
    await tick();
    nameInput?.focus();
    document.getElementById(`requirement-type-${index}`)?.scrollIntoView({ block: 'nearest' });
  }

  function makeDefault() {
    types.forEach((type, i) => { type.default = i === index; });
  }

  async function save() {
    if (saving || invalid) return;
    saving = true;
    try {
      const definitions = types.map(({ id, name, template, inheritName, inheritTemplate, ...flags }) => ({
        ...flags, id,
        name: inheritName && name.trim() === t(`requirements.type.${id}`) ? '' : name.trim(),
        template: inheritTemplate && template === getRequirementStarterContent(id, t) ? undefined : template,
      }));
      await requirements.setTypeSettings(workspaceId, { version, types: definitions });
      open = false;
      successToast(t('common.saved'));
    } catch (err) {
      errorToast(err?.message || t('requirements.updateError'));
    } finally {
      saving = false;
    }
  }
</script>

<div class="flex items-center gap-3 py-3 pl-11 pr-4">
  <div class="flex-1">
    <p class="text-sm text-ds-text">{t('requirements.manageTypes')}</p>
    <p class="text-xs text-ds-text-subtle">{t('requirements.typesHint')}</p>
  </div>
  <Button size="sm" dataTestid="requirement-types-configure" {loading} onclick={configure}>
    {t('common.configure')}
  </Button>
</div>

<Modal bind:isOpen={open} maxWidth="max-w-4xl" maxHeight="calc(100dvh - 4rem)" preventClose={saving} onSubmit={save} submitDisabled={invalid || saving}>
  <ModalHeader title={t('requirements.manageTypes')} onClose={() => { if (!saving) open = false; }} />
  {#if selected}
    <div class="grid min-h-0 overflow-y-auto sm:h-[36rem] sm:grid-cols-[18rem_1fr] sm:grid-rows-1">
      <div class="flex flex-col border-ds-border bg-ds-surface-sunken px-3 py-2 sm:min-h-0 sm:border-r">
        <div class="max-h-36 overflow-y-auto sm:max-h-none sm:flex-1">
          {#each types as type, i (i)}
            <button
              id={`requirement-type-${i}`}
              data-testid={`requirement-type-select-${type.id}`}
              type="button"
              class="flex w-full items-center justify-between gap-2 rounded px-3 py-2 text-left text-sm hover:bg-ds-background-neutral-hovered"
              class:bg-ds-surface-selected={i === index}
              aria-pressed={i === index}
              onclick={() => index = i}
            >
              <span class="break-words min-w-0">{type.name || t('requirements.addType')}</span>
              {#if type.default || !type.enabled}
                <span class="text-xs text-ds-text-subtle">{t(type.default ? 'common.default' : 'common.disabled')}</span>
              {/if}
            </button>
          {/each}
        </div>
        <Button variant="ghost" size="sm" class="mt-1 shrink-0" icon={Plus} dataTestid="requirement-type-add" disabled={invalid || types.length >= 100 || saving} onclick={addType}>
          {t('requirements.addType')}
        </Button>
      </div>
      <div class="flex min-w-0 flex-col gap-4 p-5 sm:overflow-y-auto">
        <FormField label={t('common.name')} required>
          <Input bind:inputRef={nameInput} bind:value={selected.name} maxlength={80} dataTestid="requirement-type-name" disabled={saving} />
        </FormField>
        {#if invalid}
          <p class="text-sm text-ds-text-danger">{t('requirements.uniqueTypeName')}</p>
        {/if}
        <div class="flex flex-wrap gap-4">
          <Checkbox bind:checked={selected.enabled} disabled={selected.default || saving} label={t('common.enabled')} dataTestid="requirement-type-enabled" />
          <Checkbox checked={selected.default} disabled={!selected.enabled || selected.default || saving} onchange={makeDefault} label={t('common.default')} dataTestid="requirement-type-default" />
        </div>
        <FormField label={t('requirements.starterTemplate')} class="sm:flex sm:min-h-40 sm:flex-1 sm:flex-col">
          <Textarea bind:value={selected.template} rows={10} class="font-mono sm:min-h-0 sm:flex-1" data-testid="requirement-type-template" disabled={saving} />
        </FormField>
        {#if REQUIREMENT_TYPES.includes(selected.id)}
          <Button variant="ghost" size="sm" class="self-start" disabled={saving} onclick={() => {
            selected.inheritName = true;
            selected.inheritTemplate = true;
            selected.name = t(`requirements.type.${selected.id}`);
            selected.template = getRequirementStarterContent(selected.id, t);
          }}>{t('common.reset')}</Button>
        {:else if !selected.id}
          <Button variant="ghost" size="sm" class="self-start" disabled={saving || selected.default} onclick={() => {
            types.splice(index, 1);
            index = 0;
          }}>{t('common.remove')}</Button>
        {/if}
      </div>
    </div>
  {/if}
  <DialogFooter onCancel={() => open = false} onConfirm={save} confirmLabel={t('common.save')} confirmDisabled={invalid} loading={saving} />
</Modal>
