<script>
  import { fragmentKey } from '../services/fragments.js';
  import { toExternal } from '../runtime/contextPath.js';
  import { t } from '../stores/i18n.svelte.js';
  import Spinner from './Spinner.svelte';

  let { entry, context = {} } = $props();
  const path = $derived(entry.component.split('/').map(encodeURIComponent).join('/'));
  const src = $derived(toExternal(`/api/plugins/${encodeURIComponent(entry.pluginName)}/assets/${path}`));
  const payload = $derived({ point: entry.point, key: fragmentKey(entry), context });
</script>

{#key JSON.stringify([src, payload])}
  {#await import('../services/IframePluginLoader.svelte')}
    <Spinner />
  {:then module}
    <module.default pluginName={entry.label} {src} fragment={payload} />
  {:catch}
    <p role="alert">{t('common.error')}</p>
  {/await}
{/key}
