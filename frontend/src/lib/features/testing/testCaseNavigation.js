export const TEST_CASE_NAVIGATION = Symbol('test-case-navigation');

export function caseListQuery(query) {
  const params = new URLSearchParams();
  for (const key of ['folder', 'q', 'label']) {
    if (query?.[key]) params.set(key, query[key]);
  }
  return params.size ? `?${params}` : '';
}
