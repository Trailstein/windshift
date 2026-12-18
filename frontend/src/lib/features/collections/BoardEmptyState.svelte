<script>
  import Plus from '@lucide/svelte/icons/plus';
  import Button from '../../components/Button.svelte';
  import { t } from '../../stores/i18n.svelte.js';

  let {
    text = t('items.noItems'),
    textStyle = 'color: var(--ds-text-subtle);',
    onadd = null,
  } = $props();
</script>

{#if onadd}
  <!-- shortcut-guard-exempt: Each empty cell repeats its column's add action. A shared hotkey cannot select the destination. -->
  <Button
    variant="ghost"
    fullWidth
    icon={Plus}
    class="min-h-20 border border-dashed border-ds-border-bold"
    style={textStyle}
    onclick={onadd}
    dataTestid="board-empty-add"
  >
    {t('collections.addCard')}
  </Button>
{:else}
  <div class="py-8 text-center" style={textStyle}>
    <p class="text-sm">{text}</p>
  </div>
{/if}
