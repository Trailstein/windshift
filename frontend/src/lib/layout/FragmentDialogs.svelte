<script>
  import { fragmentDialog, fragments } from '../services/fragments.js';
  import { currentRoute } from '../router.js';
  import Modal from '../dialogs/Modal.svelte';
  import ModalHeader from '../dialogs/ModalHeader.svelte';
  import FragmentFrame from '../components/FragmentFrame.svelte';
  import PluginModalContainer from './PluginModalContainer.svelte';

  const close = () => fragmentDialog.set(null);
  $effect(() => {
    void $currentRoute.path;
    return close;
  });
  $effect(() => {
    if (!$fragmentDialog) return;
    const {entry,context} = $fragmentDialog;
    if (!fragments(entry.point,context).includes(entry)) close();
  });
</script>

{#if $fragmentDialog}
  {@const {entry,context} = $fragmentDialog}
  <Modal isOpen maxWidth="max-w-4xl" onclose={close} ariaLabel={entry.label}>
    <ModalHeader title={entry.label} onclose={close} />
    <FragmentFrame {entry} {context} />
  </Modal>
{/if}
<PluginModalContainer />
