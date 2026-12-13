import ArrowDown from '@lucide/svelte/icons/arrow-down';
import ArrowUp from '@lucide/svelte/icons/arrow-up';
import ChevronsUp from '@lucide/svelte/icons/chevrons-up';
import Minus from '@lucide/svelte/icons/minus';
import { t } from '../../stores/i18n.svelte.js';

export function testCasePriorities() {
  return {
    low: {
      value: 'low',
      label: t('testing.priorityLow'),
      variant: 'neutral',
      icon: ArrowDown,
      color: 'var(--ds-text-subtle)',
    },
    medium: {
      value: 'medium',
      label: t('testing.priorityMedium'),
      variant: 'info',
      icon: Minus,
      color: 'var(--ds-status-info-text)',
    },
    high: {
      value: 'high',
      label: t('testing.priorityHigh'),
      variant: 'warning',
      icon: ArrowUp,
      color: 'var(--ds-status-warning-text)',
    },
    critical: {
      value: 'critical',
      label: t('testing.priorityCritical'),
      variant: 'danger',
      icon: ChevronsUp,
      color: 'var(--ds-status-danger-text)',
    },
  };
}

export function testCaseStatuses() {
  return {
    active: { value: 'active', label: t('common.active'), variant: 'success' },
    inactive: { value: 'inactive', label: t('common.inactive'), variant: 'neutral' },
    draft: { value: 'draft', label: t('testing.draft'), variant: 'warning' },
  };
}
