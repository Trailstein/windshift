import { tests } from '../api/tests/index.js';

/**
 * @param {number} workspaceId
 * @param {number} testId
 */
export function loadMobileTestCaseSummary(workspaceId, testId) {
  return tests.testCases.get(workspaceId, testId);
}
