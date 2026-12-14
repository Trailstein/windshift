import { backlogGroupCollapseKey, layoutSectionByGroup } from './backlogGroups.js';
import { collectionItemRowKey } from './collectionVirtualRows';

interface BacklogItem {
  id: number;
  workspace_id?: number;
}
interface BacklogSection {
  iteration: { id: number | string } | null;
  items: BacklogItem[];
}
interface GroupedRows {
  groupsByItemId: Map<number, BacklogItem | null>;
  groupOrder: Map<number, number>;
  partialSectionIds: Set<number | string>;
}
type BacklogGroup = ReturnType<typeof layoutSectionByGroup>['groups'][number];

export function projectBacklogRows(
  sections: BacklogSection[],
  collapsed: Set<number | string>,
  grouping: GroupedRows | null = null
) {
  return sections.flatMap((section) => {
    const sectionId = section.iteration?.id ?? 'unassigned';
    const header = {
      key: `section:${sectionId}`,
      kind: 'header',
      section,
      sectionId,
      item: null as BacklogItem | null,
      groupId: null as number | null,
      group: null as BacklogGroup | null,
      groupCollapseKey: null as string | null,
      partial: false,
    };
    if (collapsed.has(sectionId)) return [header];
    if (!section.items.length)
      return [header, { ...header, key: `empty:${sectionId}`, kind: 'empty' }];

    const itemRow = (item: BacklogItem, groupId: number | null = null) => ({
      ...header,
      key: collectionItemRowKey(item),
      kind: 'item',
      item,
      groupId,
    });
    if (!grouping) return [header, ...section.items.map((item) => itemRow(item))];

    const { groups, ungrouped } = layoutSectionByGroup(
      section.items,
      grouping.groupsByItemId,
      grouping.groupOrder
    );
    const partial = grouping.partialSectionIds.has(sectionId);
    const groupRows = groups.flatMap((group) => {
      const groupCollapseKey = backlogGroupCollapseKey(sectionId, group.groupId);
      const groupHeader = {
        ...header,
        key: `group:${sectionId}:${group.groupId}`,
        kind: 'group',
        group,
        groupCollapseKey,
        partial,
      };
      if (collapsed.has(groupCollapseKey)) return [groupHeader];
      return [groupHeader, ...group.items.map((item) => itemRow(item, group.groupId))];
    });
    const divider =
      groups.length > 0 && ungrouped.length > 0
        ? [{ ...header, key: `divider:${sectionId}`, kind: 'divider' }]
        : [];
    return [header, ...groupRows, ...divider, ...ungrouped.map((item) => itemRow(item))];
  });
}
