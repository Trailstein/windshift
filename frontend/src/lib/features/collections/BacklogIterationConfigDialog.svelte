<script>
  import CalendarRange from '@lucide/svelte/icons/calendar-range';
  import { untrack } from 'svelte';
  import Checkbox from '../../components/Checkbox.svelte';
  import DialogFooter from '../../dialogs/DialogFooter.svelte';
  import Modal from '../../dialogs/Modal.svelte';
  import ModalHeader from '../../dialogs/ModalHeader.svelte';
  import ItemPicker from '../../pickers/ItemPicker.svelte';
  import { t } from '../../stores/i18n.svelte.js';

  let { globalIterations, pinnedIds, showCompleted, showOpenFromCompleted, onsave, onclose } = $props();
  let completed = $state(untrack(() => showCompleted));
  let open = $state(untrack(() => showOpenFromCompleted));
  let ids = $state(untrack(() => [...pinnedIds]));
  const changed = $derived(
    completed !== showCompleted || open !== showOpenFromCompleted ||
    ids.length !== pinnedIds.size || ids.some(id => !pinnedIds.has(id))
  );

  function save() {
    if (changed) onsave({ showCompleted: completed, showOpenFromCompleted: open, globalIds: [...ids] });
  }
</script>

<Modal isOpen {onclose} onSubmit={save} submitDisabled={!changed} closeOnBackdropClick={false}
  dataTestid="backlog-iterations-dialog">
  <ModalHeader title={t('iterations.configureBacklog')} icon={CalendarRange} {onclose} />
  <div class="space-y-5 px-6 py-5">
    <div class="space-y-4 rounded-lg border border-ds-border bg-ds-surface p-4">
      <Checkbox bind:checked={completed} label={t('iterations.showCompletedIterations')}
        hint={t('iterations.showCompletedHint')} dataTestid="backlog-show-completed-iterations" />
      <Checkbox bind:checked={open} label={t('iterations.showOpenFromCompleted')}
        hint={t('iterations.showOpenFromCompletedHint')} dataTestid="backlog-show-open-from-completed" />
    </div>
    {#if globalIterations.length}
      <div>
        <div class="mb-2 text-sm text-ds-text">{t('iterations.globalIterations')}</div>
        <p class="mb-3 text-xs text-ds-text-subtle">{t('iterations.pinnedGlobalsHint')}</p>
        <ItemPicker
          bind:values={ids} multiSelect items={globalIterations}
          config={{ secondary: { text: (item) => t(`iterations.status.${item.status}`) } }}
          placeholder={t('iterations.addGlobalIteration')}
          searchTestid="backlog-global-iteration-search"
          optionTestid={(option) => `backlog-global-iteration-${option.value}`}
          class="w-full"
        />
      </div>
    {/if}
  </div>
  <DialogFooter onCancel={onclose} onConfirm={save} confirmDisabled={!changed}
    confirmLabel={t('common.save')} showKeyboardHint
    cancelTestid="backlog-iterations-cancel" confirmTestid="backlog-iterations-save" />
</Modal>
