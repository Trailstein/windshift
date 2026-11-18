<script>
  import Modal from '../../dialogs/Modal.svelte';
  import ModalHeader from '../../dialogs/ModalHeader.svelte';
  import DialogFooter from '../../dialogs/DialogFooter.svelte';
  import Select from '../../components/Select.svelte';
  import FormField from '../../components/FormField.svelte';
  import { requirements } from '../../api/requirements.js';
  import { t } from '../../stores/i18n.svelte.js';
  import { errorToast, successToast } from '../../stores/toasts.svelte.js';

  /** Move a requirement under another requirement, or back to the top level. */
  let {
    workspaceId,
    open = $bindable(false),
    requirement = null,
    allRequirements = [],
    onMoved = () => {},
  } = $props();

  const ROOT_VALUE = '__root__';
  let selectedParent = $state(ROOT_VALUE);
  let saving = $state(false);

  // The move target cannot be the requirement itself or any of its
  // descendants, otherwise the page move would create a cycle.
  const descendantPageIds = $derived.by(() => {
    if (!requirement) return new Set();
    const childrenByParent = new Map();
    for (const row of allRequirements) {
      const parentId = row.parent_id ?? null;
      const siblings = childrenByParent.get(parentId) ?? [];
      siblings.push(row);
      childrenByParent.set(parentId, siblings);
    }
    const out = new Set();
    const stack = [requirement.page_id];
    while (stack.length > 0) {
      const current = stack.pop();
      for (const child of childrenByParent.get(current) ?? []) {
        if (out.has(child.page_id)) continue;
        out.add(child.page_id);
        stack.push(child.page_id);
      }
    }
    return out;
  });

  const parentOptions = $derived.by(() => {
    if (!requirement) return [];
    const options = [{ value: ROOT_VALUE, label: t('requirements.moveTopLevel') }];
    for (const row of allRequirements) {
      if (row.page_id === requirement.page_id) continue;
      if (descendantPageIds.has(row.page_id)) continue;
      options.push({ value: String(row.page_id), label: `${row.key} · ${row.page_title}` });
    }
    return options;
  });

  $effect(() => {
    if (open && requirement) {
      selectedParent =
        requirement.parent_id != null ? String(requirement.parent_id) : ROOT_VALUE;
    }
  });

  async function submit() {
    if (!requirement) return;
    saving = true;
    try {
      const parentId = selectedParent === ROOT_VALUE ? null : Number(selectedParent);
      await requirements.move(workspaceId, requirement.requirement_number, {
        parent_id: parentId,
      });
      successToast(t('requirements.moveSuccess'));
      open = false;
      onMoved();
    } catch (err) {
      errorToast(err?.message || t('requirements.moveError'));
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:isOpen={open} maxWidth="max-w-md">
  <ModalHeader title={t('requirements.moveTitle')} onclose={() => (open = false)} />
  <div class="p-6">
    <FormField label={t('requirements.moveParent')}>
      <Select
        id="requirement-move-parent"
        bind:value={selectedParent}
        options={parentOptions}
        disabled={saving}
        dataTestid="requirement-move-parent"
      />
    </FormField>
  </div>
  <DialogFooter
    cancelLabel={t('common.cancel')}
    confirmLabel={t('common.move')}
    confirmTestid="requirement-move-confirm"
    cancelTestid="requirement-move-cancel"
    loading={saving}
    onCancel={() => (open = false)}
    onConfirm={submit}
  />
</Modal>
