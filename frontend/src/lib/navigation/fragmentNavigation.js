import Puzzle from '@tabler/icons-svelte-runes/icons/puzzle';
import { fragmentKey, fragments, fragmentTestId } from '../services/fragments.js';
import { resolvePluginIcon } from '../utils/pluginIcons.js';

export const fragmentViews = {
  'global-extension': 'global.navigation',
  'workspace-extension': 'workspace.navigation',
  'workspace-settings-extension': 'workspace.settings.tab',
  'workspace-testing-extension': 'testing.navigation',
  'workspace-collection-extension': 'collection.view',
  'collection-extension': 'collection.view',
};

function basePath(point, workspaceId, collectionId) {
  const workspace = workspaceId ? `/workspaces/${workspaceId}` : '';
  switch (point) {
    case 'global.navigation':
      return '/extensions';
    case 'workspace.navigation':
      return `${workspace}/extensions`;
    case 'workspace.settings.tab':
      return `${workspace}/settings/extensions`;
    case 'testing.navigation':
      return `${workspace}/tests/extensions`;
    case 'collection.view':
      return `${workspace}/collections/${collectionId}/extensions`;
    case 'manage.navigation':
      return '/manage';
    default:
      return null;
  }
}

export function fragmentLinks(point, context = {}, permissions = {}) {
  const { workspaceId, collectionId } = context;
  if (point === 'collection.view' && !collectionId) return [];
  const base = basePath(point, workspaceId, collectionId);
  return fragments(point, context)
    .filter(
      (entry) =>
        point !== 'manage.navigation' ||
        (!permissions.isSystemAdmin && permissions[entry.capability] === true)
    )
    .map((entry) => ({
      id: fragmentKey(entry),
      label: entry.label,
      icon: resolvePluginIcon(entry.icon, Puzzle),
      href: `${base}/${fragmentKey(entry)}`,
      testId: fragmentTestId(entry),
      entry,
    }));
}
