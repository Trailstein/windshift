import { authStore } from '../stores/auth.svelte.js';
import { formatDateTimeLocale, formatInstant, getUserTimezone } from './dateFormatter.js';

/**
 * Format an instant in the acting user's validated display timezone.
 * @param {string|number|Date} value
 * @returns {string}
 */
export function formatAuthenticatedDateTime(value) {
  return formatDateTimeLocale(value, getUserTimezone(authStore?.currentUser));
}

/**
 * Format an instant with custom options in the acting user's timezone.
 * @param {string|number|Date} value
 * @param {Intl.DateTimeFormatOptions} options
 * @returns {string}
 */
export function formatAuthenticatedInstant(value, options = {}) {
  return formatInstant(value, getUserTimezone(authStore?.currentUser), options);
}
