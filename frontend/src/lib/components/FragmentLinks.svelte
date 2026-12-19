<script>
  import { fragmentLinks } from '../navigation/fragmentNavigation.js';
  import { currentRoute } from '../router.js';
  import Button from './Button.svelte';

  let { point, context = {}, collapsed = false } = $props();
</script>

{#each fragmentLinks(point, context) as link (link.id)}
  <Button
    href={link.href}
    ariaLabel={link.label}
    title={link.label}
    dataTestid={link.testId}
    variant={$currentRoute.path === link.href ? 'selected' : 'ghost'}
    icon={link.icon}
    fullWidth={!collapsed}
    class={collapsed ? '' : 'justify-start'}
  >
    {#if !collapsed}{link.label}{/if}
  </Button>
{/each}
