<script>
  import { fragmentKey, fragments, fragmentTestId, openFragment } from '../services/fragments.js';
  import { extensions } from '../stores/extensions.svelte.js';
  import { resolvePluginIcon } from '../utils/pluginIcons.js';
  import Button from './Button.svelte';
  import FragmentFrame from './FragmentFrame.svelte';
  import Modal from '../dialogs/Modal.svelte';
  import ModalHeader from '../dialogs/ModalHeader.svelte';

  let { point, context = {}, registry = undefined } = $props();
  const portal = $derived(point.startsWith('portal.'));
  const entries = $derived(fragments(point, context, portal ? registry ?? {} : extensions.value));
  let expanded = $state({});
  let selected = $state('');
  const headings = {};
  const active = $derived(entries.find(entry => fragmentKey(entry) === selected));

  export function reveal(key) {
    expanded[key] = true;
    headings[key]?.focus();
    headings[key]?.scrollIntoView?.({ block: 'nearest' });
  }
</script>

{#each entries as entry (fragmentKey(entry))}
  {@const key = fragmentKey(entry)}
  {#if entry.kind === 'panel'}
    <details bind:open={expanded[key]} class="my-2 min-w-0" data-testid={fragmentTestId(entry)}>
      <summary bind:this={headings[key]} class="cursor-pointer py-2 font-medium">{entry.label}</summary>
      {#if expanded[key]}
        <FragmentFrame {entry} {context} />
      {/if}
    </details>
  {:else if entry.kind === 'section'}
    <span class="text-ds-text-subtle">{entry.label}</span>
  {:else}
    <Button
      variant="ghost"
      size="sm"
      icon={resolvePluginIcon(entry.icon, null)}
      title={entry.description || entry.label}
      dataTestid={fragmentTestId(entry)}
      onclick={() => portal ? selected = key : openFragment(entry, context)}
    >
      {entry.label}
    </Button>
  {/if}
{/each}
{#if portal && active}
  <Modal isOpen maxWidth="max-w-4xl" onclose={() => selected = ''}>
    <ModalHeader title={active.label} onclose={() => selected = ''} />
    <FragmentFrame entry={active} {context} />
  </Modal>
{/if}
