export function buildFolderTree(folders = []) {
  const folderMap = new Map();
  (folders || []).forEach((folder) => {
    folderMap.set(folder.id, {
      ...folder,
      children: [],
    });
  });

  folderMap.forEach((folder) => {
    if (folder.parent_id && folderMap.has(folder.parent_id)) {
      folderMap.get(folder.parent_id).children.push(folder);
    }
  });

  const roots = [];
  folderMap.forEach((folder) => {
    if (!folder.parent_id || !folderMap.has(folder.parent_id)) {
      roots.push(folder);
    }
  });

  const sortNodes = (nodes) => {
    nodes.sort((a, b) => {
      const orderDiff = (a.sort_order || 0) - (b.sort_order || 0);
      if (orderDiff !== 0) return orderDiff;
      return a.name.localeCompare(b.name);
    });
    nodes.forEach((child) => sortNodes(child.children));
  };

  sortNodes(roots);
  return roots;
}

export function flattenFolderTree(tree = [], collapsed = new Set()) {
  const result = [];
  const traverse = (nodes, depth = 0) => {
    nodes.forEach((node) => {
      result.push({ node, depth });
      if (node.children && node.children.length > 0 && !collapsed.has(node.id)) {
        traverse(node.children, depth + 1);
      }
    });
  };
  traverse(tree, 0);
  return result;
}
