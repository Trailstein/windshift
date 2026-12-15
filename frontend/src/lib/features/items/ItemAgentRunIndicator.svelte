<script>
  // Live "agent working" indicator for the comments view. It reads the same
  // run list as the Agent log tab: a run is in flight until it reaches a
  // terminal status. Stale runners are reaped server-side, so a lingering
  // "running" status self-heals instead of pinning the indicator forever.
  import { onMount } from 'svelte';
  import ColorDot from '../../components/ColorDot.svelte';
  import { agentRuns } from '../../api/agentRuns.js';
  import { t } from '../../stores/i18n.svelte.js';

  let { itemId, onOpenLog = undefined, onRunsFound = undefined } = $props();

  const TERMINAL = ['succeeded', 'failed', 'canceled', 'killed'];
  const POLL_MS = 10_000;

  let activeRun = $state(null);
  let disposed = false;

  async function load() {
    const id = itemId;
    try {
      const runs = await agentRuns.listForItem(id, { limit: 10 });
      if (disposed || id !== itemId) return;
      if (runs?.length) onRunsFound?.();
      activeRun = (runs || []).find((run) => !TERMINAL.includes(run.status)) || null;
    } catch {
      // The indicator is passive; a failed probe just hides it.
      if (!disposed && id === itemId) activeRun = null;
    }
  }

  onMount(() => {
    load();
    const timer = setInterval(load, POLL_MS);
    return () => {
      disposed = true;
      clearInterval(timer);
    };
  });
</script>

{#if activeRun}
  {@const running = activeRun.status === 'running'}
  <button
    type="button"
    class="inline-flex items-center gap-1.5 rounded px-2 py-1 text-xs transition-colors hover:opacity-80 {running ? 'bg-ds-status-success-bg text-ds-status-success-text' : 'bg-ds-status-neutral-bg text-ds-status-neutral-text'}"
    onclick={() => onOpenLog?.()}
    title={t('items.agentLog')}
    data-testid="item-agent-run-indicator"
  >
    <ColorDot
      color={running ? 'var(--ds-status-success-solid)' : 'var(--ds-accent-gray)'}
      size="xs"
      pulse={running}
    />
    <span>{running ? t('items.agentRunning') : t('items.agentQueued')}</span>
  </button>
{/if}
