import { fetchAPIV2, fetchV2Data } from './core.js';
import { buildQueryString } from './utils.js';

/**
 * Workspace requirements API client (page-backed managed documents).
 *
 * @typedef {Object} RequirementListParams
 * @property {string} [q]
 * @property {string} [requirement_type]
 * @property {string} [status]
 * @property {number} [owner_id]
 * @property {string} [has_item_links]
 * @property {string} [has_test_links]
 * @property {string} [label_ids] comma-separated page label IDs
 * @property {number} [limit]
 * @property {number} [offset]
 */

export const requirements = {
  typeSettings: (workspaceId) => fetchV2Data(`/workspaces/${workspaceId}/requirements/types`),

  setTypeSettings: (workspaceId, settings) =>
    fetchV2Data(`/workspaces/${workspaceId}/requirements/types`, {
      method: 'PUT',
      body: JSON.stringify(settings),
    }),

  keySettings: (workspaceId) => fetchV2Data(`/workspaces/${workspaceId}/requirements/key-settings`),

  setKeySegment: (workspaceId, body) =>
    fetchV2Data(`/workspaces/${workspaceId}/requirements/key-settings`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),

  /** @param {number} workspaceId @param {RequirementListParams} [params] */
  list: async (workspaceId, params = {}) => {
    const document = await fetchAPIV2(
      `/workspaces/${workspaceId}/requirements${buildQueryString(params)}`
    );
    return {
      items: Array.isArray(document?.data) ? document.data : [],
      pagination: document?.pagination ?? null,
    };
  },

  listKeys: (workspaceId) => fetchV2Data(`/workspaces/${workspaceId}/requirements/keys`),

  listTree: (workspaceId) => fetchV2Data(`/workspaces/${workspaceId}/requirements/tree`),

  move: (workspaceId, requirementNumber, body) =>
    fetchV2Data(`/workspaces/${workspaceId}/requirements/${requirementNumber}/move`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  get: (workspaceId, requirementNumber) =>
    fetchV2Data(`/workspaces/${workspaceId}/requirements/${requirementNumber}`),

  create: (workspaceId, body) =>
    fetchV2Data(`/workspaces/${workspaceId}/requirements`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  update: (workspaceId, requirementNumber, patch) =>
    fetchV2Data(`/workspaces/${workspaceId}/requirements/${requirementNumber}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/merge-patch+json' },
      body: JSON.stringify(patch),
    }),

  getHistory: (workspaceId, requirementNumber) =>
    fetchV2Data(`/workspaces/${workspaceId}/requirements/${requirementNumber}/history`),

  promote: (workspaceId, pageId, body) =>
    fetchV2Data(`/workspaces/${workspaceId}/pages/${pageId}/promote-to-requirement`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  getByPage: (workspaceId, pageId) =>
    fetchV2Data(`/workspaces/${workspaceId}/pages/${pageId}/requirement`),
};
