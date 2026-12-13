import { fetchV2Data } from './core.js';

/**
 * Append run-list pagination options to the query string.
 * @param {{ limit?: number, cursor?: string }} opts
 * @returns {string} query string with leading '?' when non-empty
 */
function runListQuery(opts) {
  const params = new URLSearchParams();
  if (opts.limit) params.set('page_size', String(opts.limit));
  if (opts.cursor) params.set('cursor', opts.cursor);
  const qs = params.toString();
  return qs ? `?${qs}` : '';
}

export const agentRuns = {
  /**
   * List the workspace's recent agent runs.
   * @param {number} workspaceId
   * @param {{ limit?: number, cursor?: string }} [opts]
   * @param {object} [requestOptions]
   */
  listForWorkspace: async (workspaceId, opts = {}, requestOptions = {}) => {
    const response = await fetchV2Data(
      `/workspaces/${workspaceId}/agent-runs${runListQuery(opts)}`,
      requestOptions
    );
    return response?.runs || [];
  },

  /**
   * List the runs triggered against one work item (newest first) — backs
   * the item-detail "Agent log" tab (WI-260).
   * @param {number} itemId
   * @param {{ limit?: number, cursor?: string }} [opts]
   */
  listForItem: async (itemId, opts = {}) => {
    const response = await fetchV2Data(`/items/${itemId}/agent-runs${runListQuery(opts)}`);
    return response?.runs || [];
  },

  /** Get a single run by id. */
  get: (runId) => fetchV2Data(`/agent-runs/${runId}`),

  /**
   * Get the run's metered LLM usage totals: prompt/completion/total tokens,
   * cost_usd (null when rates are unknown), and call count (WI-494).
   */
  usage: (runId) => fetchV2Data(`/agent-runs/${runId}/usage`),

  listEventsAfter: async (runId, cursor = '') => {
    const query = runListQuery({ cursor, limit: 200 });
    const page = await fetchV2Data(`/agent-runs/${runId}/events${query}`);
    const next = page?.next_cursor || cursor;
    return {
      events: next !== cursor && Array.isArray(page?.events) ? page.events : [],
      cursor: next,
      hasMore: next !== cursor && page?.has_more === true,
    };
  },

  /**
   * Cancel an in-flight run (workspace admin). Idempotent. With { force: true }
   * the run's row is transitioned to canceled directly even if the cooperative
   * cancel can't reach the worker — the escape hatch for a phantom run (a runner
   * that lost its terminal report and keeps the run 'running'). WI-512.
   */
  cancel: (runId, { force = false } = {}) =>
    fetchV2Data(`/agent-runs/${runId}/cancel${force ? '?force=true' : ''}`, {
      method: 'POST',
    }),

  /**
   * Manually re-run the agent that last worked an item (the item agent-log
   * "Re-run" button). Enqueues a fresh run reusing the last run's binding.
   * Returns { started }: false means a run was already queued/running, so the
   * call was a no-op. Requires item.edit.
   */
  rerun: (itemId) =>
    fetchV2Data(`/items/${itemId}/agent-runs`, {
      method: 'POST',
    }),
};
