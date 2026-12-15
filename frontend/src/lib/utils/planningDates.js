import { t } from '../stores/i18n.svelte.js';
import { daysUntil } from './dateFormatter.js';

export function iterationDeadline(endDate, status) {
  if (!endDate || status === 'completed' || status === 'cancelled') return null;
  return daysUntil(endDate, {
    overdue: (count) => t('iterations.daysOverdue', { count }),
    today: t('iterations.endsToday'),
    oneDay: t('iterations.oneDayRemaining'),
    remaining: (count) => t('iterations.daysRemaining', { count }),
  });
}

export function milestoneDeadline(targetDate, status) {
  if (!targetDate || status === 'completed' || status === 'cancelled') return null;
  return daysUntil(targetDate, {
    overdue: (count) => t('milestones.daysOverdue', { count }),
    today: t('milestones.dueToday'),
    oneDay: t('milestones.oneDayRemaining'),
    remaining: (count) => t('milestones.daysRemaining', { count }),
  });
}
