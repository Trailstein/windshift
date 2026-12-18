<script>
  import Link from '../components/Link.svelte';
  import { itemModalStore } from '../stores/itemModalStore.svelte.js';

  let { type, id, workspaceId, children, ...attributes } = $props();

  const href = $derived(type === 'item'
    ? `/workspaces/${workspaceId}/items/${id}`
    : `/${type}s/${id}${workspaceId ? `?workspaceId=${workspaceId}` : ''}`);

  function openItem(event) {
    event.preventDefault();
    itemModalStore.open(id, workspaceId);
  }
</script>

<Link
  {...attributes}
  {href}
  data-testid={`workspace-widget-${type}-${id}`}
  onClick={type === 'item' ? openItem : null}
>
  {@render children()}
</Link>
