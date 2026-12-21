import { GENERIC_SUBTASK_HIERARCHY_LEVEL } from '../../utils/hierarchy.js';

/**
 * @typedef {{ typeId: number, level: number }} BacklogGrouping
 */

/**
 * Item types a backlog can be grouped by: every type that can parent another
 * item, i.e. everything except the generic sub-task level.
 *
 * @template {{ hierarchy_level?: number }} T
 * @param {Array<T>} itemTypes
 * @returns {Array<T>}
 */
export function groupableItemTypes(itemTypes = []) {
  return itemTypes.filter((type) => {
    const level = Number(type.hierarchy_level);
    return Number.isFinite(level) && level >= 0;
  });
}

/**
 * Resolves the configured grouping type. Grouping is off when no type is
 * configured or the configured type no longer exists.
 *
 * @param {Array<{ id: number, hierarchy_level?: number }>} itemTypes
 * @param {number|null|undefined} typeId view_settings.backlog_group_item_type_id
 * @returns {BacklogGrouping|null}
 */
export function resolveBacklogGrouping(itemTypes = [], typeId) {
  if (!typeId) return null;
  const type = groupableItemTypes(itemTypes).find((candidate) => candidate.id === typeId);
  return type ? { typeId: type.id, level: Number(type.hierarchy_level) } : null;
}

/**
 * Whether an item's group ancestor may sit above it, so its parent chain has
 * to be loaded. Items at or above the grouping level can only head a group
 * or stay ungrouped.
 *
 * @param {{ parent_id?: number|null, item_type_id?: number }} item
 * @param {Map<number, { hierarchy_level?: number }>} typesById
 * @param {BacklogGrouping} grouping
 * @returns {boolean}
 */
export function needsGroupAncestors(item, typesById, grouping) {
  if (item.parent_id == null) return false;
  const type = typesById.get(item.item_type_id);
  if (!type) return true;
  const level = Number(type.hierarchy_level);
  return level === GENERIC_SUBTASK_HIERARCHY_LEVEL || level > grouping.level;
}

/**
 * @param {Array<{ id: number, item_type_id?: number }>} items backlog rows
 * @param {Map<number, Array<{ id: number, item_type_id?: number }>>} ancestorsByItemId root -> parent chains
 * @param {BacklogGrouping} grouping
 * @returns {Map<number, object|null>} group item per backlog item; a group item maps to itself
 */
export function resolveItemGroups(items, ancestorsByItemId, grouping) {
  const loadedById = new Map(items.map((item) => [item.id, item]));
  const isGroupItem = (item) => item.item_type_id === grouping.typeId;
  const parents = new Map();
  for (const item of items) {
    if (isGroupItem(item)) {
      parents.set(item.id, item);
      continue;
    }
    const chain = ancestorsByItemId.get(item.id) ?? [];
    let parent = null;
    for (let index = chain.length - 1; index >= 0; index -= 1) {
      if (isGroupItem(chain[index])) {
        parent = loadedById.get(chain[index].id) ?? chain[index];
        break;
      }
    }
    parents.set(item.id, parent);
  }
  return parents;
}

/**
 * @param {{ frac_index?: string|null }} left
 * @param {{ frac_index?: string|null }} right
 * @returns {number}
 */
function compareRank(left, right) {
  if (!left.frac_index || !right.frac_index) {
    return (left.frac_index ? 0 : 1) - (right.frac_index ? 0 : 1);
  }
  if (left.frac_index === right.frac_index) return 0;
  return left.frac_index < right.frac_index ? -1 : 1;
}

/**
 * @param {Map<number, { id: number, frac_index?: string|null }|null>} groupsByItemId
 * @returns {Array<{ id: number, frac_index?: string|null }>} distinct parents in rank order
 */
export function rankGroups(groupsByItemId) {
  const distinct = new Map();
  for (const parent of groupsByItemId.values()) {
    if (parent && !distinct.has(parent.id)) distinct.set(parent.id, parent);
  }
  return [...distinct.values()].sort(compareRank);
}

/**
 * @param {Array<{ id: number }>} items one section's backlog rows in rank order
 * @param {Map<number, { id: number }|null>} groupsByItemId
 * @param {Map<number, number>} groupOrder parent id -> position from rankGroups
 * @returns {{
 *   groups: Array<{ groupId: number, parent: object, headerInSection: boolean, items: Array<object> }>,
 *   ungrouped: Array<object>,
 * }}
 */
export function layoutSectionByGroup(items, groupsByItemId, groupOrder) {
  const groups = new Map();
  const ungrouped = [];
  const groupFor = (parent) => {
    let group = groups.get(parent.id);
    if (!group) {
      group = { groupId: parent.id, parent, headerInSection: false, items: [] };
      groups.set(parent.id, group);
    }
    return group;
  };
  for (const item of items) {
    const parent = groupsByItemId.get(item.id) ?? null;
    if (!parent) ungrouped.push(item);
    else if (parent.id === item.id) groupFor(parent).headerInSection = true;
    else groupFor(parent).items.push(item);
  }
  const position = (group) => groupOrder.get(group.groupId) ?? Number.MAX_SAFE_INTEGER;
  return {
    groups: [...groups.values()].sort((left, right) => position(left) - position(right)),
    ungrouped,
  };
}

/**
 * @param {Array<{ id: number }>} siblings
 * @param {number[]} draggedIds in backlog order
 * @param {number} targetId
 * @param {'top'|'bottom'} edge
 * @returns {{ previous_item_id: number|null, next_item_id: number|null }|null}
 */
export function backlogReorderNeighbors(siblings, draggedIds, targetId, edge) {
  const moving = new Set(draggedIds);
  const others = siblings.filter((item) => !moving.has(item.id));
  if (siblings.length - others.length !== draggedIds.length) return null;
  const targetIndex = others.findIndex((item) => item.id === targetId);
  if (targetIndex === -1) return null;
  const previousIndex = edge === 'top' ? targetIndex - 1 : targetIndex;
  if (draggedIds.every((id, index) => siblings[previousIndex + 1 + index]?.id === id)) return null;
  return {
    previous_item_id: others[previousIndex]?.id ?? null,
    next_item_id: others[previousIndex + 1]?.id ?? null,
  };
}

/**
 * Drag-state key for a group header; the same parent heads a group in every
 * section that holds its items.
 *
 * @param {number|string} sectionId
 * @param {number} groupId
 * @returns {string}
 */
export function groupHeaderDragKey(sectionId, groupId) {
  return `group-header:${sectionId}:${groupId}`;
}

/**
 * @param {number|string} sectionId
 * @param {number|string} groupId
 * @returns {string}
 */
export function backlogGroupCollapseKey(sectionId, groupId) {
  return `backlog-group:${sectionId}:${groupId}`;
}
