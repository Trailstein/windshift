function combineQL(baseQL, partitionQL) {
  return baseQL ? `(${baseQL}) AND (${partitionQL})` : partitionQL;
}

export function backlogVisibilityQL(baseQL, closedIterations) {
  if (closedIterations == null || closedIterations === 'all') return baseQL;
  const visible = 'iterationStatus IS NULL OR iterationStatus NOT IN ("completed", "cancelled")';
  return combineQL(
    baseQL,
    closedIterations === 'open' ? `${visible} OR statusCompleted = false` : visible
  );
}

/**
 * Split the backlog into disjoint server-side projections. Visible iteration
 * items are loaded completely; everything else remains in the paginated
 * Backlog section.
 */
export function buildBacklogPartitionQueries(baseQL) {
  return {
    iterationQL: combineQL(baseQL, 'iterationId IS NOT NULL'),
    remainderQL: combineQL(baseQL, 'iterationId IS NULL'),
  };
}
