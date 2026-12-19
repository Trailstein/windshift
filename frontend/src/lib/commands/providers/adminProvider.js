import { resolveAdminGroups } from '../../admin/adminNavigation.js';
import { extensions, getExtensionsForPoint } from '../../stores/extensions.svelte.js';
import { BUCKET } from '../buckets.js';
import { createCommand } from '../types.js';

/**
 * Admin tab commands, gated by canAccessAdmin. Mirrors the admin sidebar:
 * the static registry plus plugin-provided `admin.tab` extensions, which
 * Admin.svelte merges from the same extension point.
 */
export function adminProvider(ctx) {
  const { t, permissions } = ctx;
  if (!permissions?.canAccessAdmin) return [];

  const out = [];
  for (const group of resolveAdminGroups(t, getExtensionsForPoint(extensions.value, 'admin.tab'))) {
    for (const item of group.items) {
      out.push(
        createCommand({
          id: item.isPlugin ? `admin-plugin-${item.id}` : `admin-${item.id}`,
          label: item.label,
          description: item.description || '',
          bucket: BUCKET.ADMIN,
          keywords: [
            'admin',
            item.id.replace(/-/g, ' '),
            ...(item.isPlugin ? ['plugin', group.label] : []),
          ],
          url: `/admin/${item.id}`,
        })
      );
    }
  }

  return out;
}
