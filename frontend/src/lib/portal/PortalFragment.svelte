<script>
  import FragmentSlot from '../components/FragmentSlot.svelte';
  import { portalAuthStore } from '../stores/portalAuth.svelte.js';
  import { portalCustomizationStore } from '../stores/portal.svelte.js';

  let { point, requestId = undefined } = $props();
  const slug = $derived(portalCustomizationStore.currentSlug);
</script>

{#if slug && $portalAuthStore.isAuthenticated && $portalAuthStore.customer && !$portalAuthStore.isInternal}
  {#key JSON.stringify([slug,$portalAuthStore.customer.id,requestId])}
    <FragmentSlot {point} context={{slug,requestId}} registry={$portalAuthStore.userBootstrap?.extensions} />
  {/key}
{/if}
