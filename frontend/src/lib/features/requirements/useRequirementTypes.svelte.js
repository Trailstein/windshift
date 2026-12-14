import { requirements } from '../../api/requirements.js';
import { t } from '../../stores/i18n.svelte.js';
import { errorToast } from '../../stores/toasts.svelte.js';

export function useRequirementTypes(getWorkspaceId) {
  let types = $state.raw([]);
  $effect(() => {
    const id = getWorkspaceId();
    types = [];
    if (!id) return;
    let cancelled = false;
    requirements
      .typeSettings(id)
      .then((settings) => {
        if (!cancelled) types = settings.types;
      })
      .catch((err) => {
        if (!cancelled) errorToast(err?.message || t('requirements.loadError'));
      });
    return () => {
      cancelled = true;
    };
  });
  return {
    get types() {
      return types;
    },
  };
}
