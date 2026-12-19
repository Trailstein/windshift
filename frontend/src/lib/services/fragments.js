import { writable } from 'svelte/store';
import { extensions } from '../stores/extensions.svelte.js';
import { resolvePluginIcon } from '../utils/pluginIcons.js';

export const fragmentDialog = writable(null);
export const fragmentKey = (entry) => `${entry.pluginName}:${entry.id}`;
export const fragmentTestId = (entry) => `fragment-${entry.pluginName}-${entry.id}`;

export function itemContext(item, canEdit = false) {
  return {
    itemId: item?.id,
    workspaceId: item?.workspace_id,
    itemTypeId: item?.item_type_id,
    canEdit,
  };
}

function matches({ when }, context) {
  if (!when) return true;
  if (when.canEdit && context.canEdit !== true) return false;
  const scopes = context.items ?? [context];
  return (
    scopes.length > 0 &&
    scopes.every(
      ({ workspaceId, itemTypeId }) =>
        (!when.workspaceIds?.length || when.workspaceIds.includes(Number(workspaceId))) &&
        (!when.itemTypeIds?.length || when.itemTypeIds.includes(Number(itemTypeId)))
    )
  );
}

export function fragments(point, context = {}, registry = extensions.value) {
  const entries = registry?.[point];
  if (!entries?.length) return [];
  const visible = entries.filter(
    (entry) =>
      matches(entry, context) &&
      (!entry.target ||
        registry['item.detail.sidebar']?.some(
          (panel) => fragmentKey(panel) === entry.target.reveal && matches(panel, context)
        ))
  );
  const groups = new Map();
  for (const entry of visible) {
    if (entry.kind === 'section') continue;
    const key = entry.section || 'plugins';
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(entry);
  }
  const result = groups.get('plugins') ?? [];
  for (const section of visible) {
    if (section.kind !== 'section') continue;
    const children = groups.get(fragmentKey(section));
    if (children?.length) result.push(section, ...children);
  }
  return result;
}

export function fragmentTabs(point, context = {}) {
  return fragments(point, context).map((entry) => ({
    id: fragmentKey(entry),
    label: entry.label,
    icon: resolvePluginIcon(entry.icon, null),
    testid: fragmentTestId(entry),
    entry,
  }));
}

export function widgetCards(point, context = {}) {
  return fragments(point, context).map((entry) => ({
    type: `plugin:${fragmentKey(entry)}`,
    name: entry.label,
    description: entry.description,
    icon: entry.icon,
  }));
}

export function widgetDefinition(type) {
  return type.startsWith('plugin:')
    ? { type: 'plugin-widget', config: { key: type.slice(7) } }
    : { type, config: {} };
}

export function widgetFragment(widget, point, context = {}) {
  if (widget.type !== 'plugin-widget') return null;
  return fragments(point, context).find((entry) => fragmentKey(entry) === widget.config?.key);
}

export function openFragment(entry, context) {
  fragmentDialog.set({ entry, context });
}

export function fragmentMenu(point, context = {}, reveal = null) {
  return fragments(point, context).map((entry) =>
    entry.kind === 'section'
      ? { id: fragmentKey(entry), type: 'text', text: entry.label }
      : {
          id: fragmentKey(entry),
          type: 'regular',
          title: entry.label,
          testid: fragmentTestId(entry),
          icon: resolvePluginIcon(entry.icon, null),
          onClick: () =>
            entry.target ? reveal?.(entry.target.reveal) : openFragment(entry, context),
        }
  );
}

export function appendFragmentMenu(items, point, context, reveal = null) {
  const extra = fragmentMenu(point, context, reveal);
  if (!extra.length) return items;
  const next = [...items];
  let at = next.findIndex((item) => item.id === 'delete');
  if (at < 0) at = next.length;
  if (next[at - 1]?.type === 'divider') at--;
  next.splice(at, 0, ...extra);
  return next;
}
