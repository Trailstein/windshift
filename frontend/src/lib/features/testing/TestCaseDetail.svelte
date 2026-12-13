<script>
  import TestCaseViewModal from '../../dialogs/TestCaseViewModal.svelte';
  import { currentRoute, navigate } from '../../router.js';
  import { caseListQuery } from './testCaseNavigation.js';
  import { t } from '../../stores/i18n.svelte.js';
  import { useGradientStyles } from '../../stores/workspaceGradient.svelte.js';

  let { workspaceId = null, testCaseId = null, from = null } = $props();
  const styles = useGradientStyles();

  function goBack() {
    const suffix = from === 'reports' ? '/reports' : caseListQuery($currentRoute.query);
    navigate(`/workspaces/${workspaceId}/tests${suffix}`);
  }
</script>

<div class="min-h-full p-4 sm:p-6" data-testid="test-case-detail">
  <TestCaseViewModal
    isOpen={true}
    {testCaseId}
    {workspaceId}
    embedded={true}
    glass={styles.hasCustomBackground}
    listQuery={caseListQuery($currentRoute.query)}
    backLabel={from === 'reports' ? t('testing.testReportsTitle') : t('testing.backToTestCases')}
    onclose={goBack}
  />
</div>
