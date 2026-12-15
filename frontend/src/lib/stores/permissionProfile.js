import { permissions } from '../api/permissions.js';

// One permission-profile request feeds both the global and workspace permission
// stores. Entries are scoped to an authenticated-shell generation so remounts
// and re-authentication get fresh data without duplicating the request within a
// single bootstrap.
const profiles = new Map();
let generation = 0;

function cacheKey(userId) {
  return `${generation}:${userId}`;
}

export function beginPermissionProfileGeneration() {
  generation += 1;
  profiles.clear();
  return generation;
}

export function loadPermissionProfile(userId) {
  if (!userId) {
    return Promise.resolve({ global_permissions: [], workspace_permissions: {} });
  }

  const key = cacheKey(userId);
  const cached = profiles.get(key);
  if (cached) return cached;

  const request = permissions.getUserPermissions(userId).catch((error) => {
    // Failed requests are retryable; only successful profiles stay cached for
    // the current authenticated-shell generation.
    profiles.delete(key);
    throw error;
  });
  profiles.set(key, request);
  return request;
}

export async function refreshPermissionProfile(userId, isCurrent) {
  const key = cacheKey(userId);
  const profile = await permissions.getUserPermissions(userId);
  if (!isCurrent() || key !== cacheKey(userId)) return false;
  profiles.set(key, Promise.resolve(profile));
  return true;
}

export function clearPermissionProfiles() {
  generation += 1;
  profiles.clear();
}
