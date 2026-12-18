<script>
  import ArrowUp from '@lucide/svelte/icons/arrow-up';
  import ArrowDown from '@lucide/svelte/icons/arrow-down';
  import ArrowUpDown from '@lucide/svelte/icons/arrow-up-down';

  let { testid, direction, onclick, children } = $props();
</script>

<button
  type="button"
  data-testid={testid}
  class="group inline-flex items-center gap-1 cursor-pointer select-none"
  {onclick}
>
  {@render children()}
  {#if direction === 'asc'}
    <ArrowUp class="w-3.5 h-3.5 text-ds-text-subtle" />
  {:else if direction === 'desc'}
    <ArrowDown class="w-3.5 h-3.5 text-ds-text-subtle" />
  {:else}
    <ArrowUpDown class="w-3.5 h-3.5 text-ds-text-subtle opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 pointer-coarse:opacity-100 transition-opacity" />
  {/if}
</button>
